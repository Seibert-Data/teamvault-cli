// Copyright (c) 2016-2026 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"

	"github.com/bborbe/errors"
	"github.com/spf13/cobra"

	teamvault "github.com/Seibert-Data/teamvault-cli/v5/pkg"
)

// infoField is one line of `info` output, or one key of its JSON object.
type infoField struct {
	name  string
	value string
}

// createInfoCommand builds the `info` subcommand, which prints a secret's
// fields in one call. Missing/empty fields print empty rather than erroring,
// since not every TeamVault secret populates every field. With --metadata-only
// neither the password nor the file is requested from the server.
func createInfoCommand(ctx context.Context, sf *SharedFlags) *cobra.Command {
	var (
		keyFlag      string
		asJSON       bool
		metadataOnly bool
	)

	cmd := &cobra.Command{
		Use:   "info [key]",
		Short: "Retrieve username, url, password, file, name, and description for a TeamVault secret",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			key, err := resolveKey(cmd, args)
			if err != nil {
				return err
			}
			conn, err := sf.buildConnector(ctx)
			if err != nil {
				return err
			}
			read := readInfo
			if metadataOnly {
				read = readMetadataInfo
			}
			fields, err := read(ctx, cmd.ErrOrStderr(), conn, key)
			if err != nil {
				return err
			}
			return writeInfo(ctx, cmd.OutOrStdout(), fields, asJSON)
		},
	}

	cmd.Flags().
		StringVar(&keyFlag, "teamvault-key", "", "teamvault key (alternative to positional argument)")
	cmd.Flags().BoolVar(&asJSON, "json", false, "print output as a JSON object")
	cmd.Flags().BoolVar(
		&metadataOnly,
		"metadata-only",
		false,
		"print only name, username, url, and description; never requests the password or file",
	)

	return cmd
}

// readMetadata reads a secret's metadata without requesting its value.
func readMetadata(
	ctx context.Context,
	conn teamvault.Connector,
	key teamvault.Key,
) (teamvault.Metadata, error) {
	reader, ok := conn.(teamvault.MetadataReader)
	if !ok {
		return teamvault.Metadata{}, errors.Errorf(ctx, "connector %T cannot read metadata", conn)
	}
	return reader.Metadata(ctx, key)
}

// readMetadataInfo reads the --metadata-only fields.
func readMetadataInfo(
	ctx context.Context,
	_ io.Writer,
	conn teamvault.Connector,
	key teamvault.Key,
) ([]infoField, error) {
	metadata, err := readMetadata(ctx, conn, key)
	if err != nil {
		return nil, errors.Wrap(ctx, err, "get metadata failed")
	}
	return []infoField{
		{name: "username", value: metadata.Username.String()},
		{name: "url", value: metadata.Url.String()},
		{name: "name", value: metadata.Name.String()},
		{name: "description", value: metadata.Description.String()},
	}, nil
}

// readInfo reads all fields. Name and description are not cached, so with
// --cache and an unreachable server only the other four can be served. They are
// then left out with a warning: failing would break offline use of `info`, and
// printing them empty would claim the secret has none.
func readInfo(
	ctx context.Context,
	errOut io.Writer,
	conn teamvault.Connector,
	key teamvault.Key,
) ([]infoField, error) {
	username, err := conn.User(ctx, key)
	if err != nil {
		return nil, errors.Wrap(ctx, err, "get user failed")
	}
	url, err := conn.Url(ctx, key)
	if err != nil {
		return nil, errors.Wrap(ctx, err, "get url failed")
	}
	password, err := conn.Password(ctx, key)
	if err != nil {
		return nil, errors.Wrap(ctx, err, "get password failed")
	}
	file, err := conn.File(ctx, key)
	if err != nil {
		return nil, errors.Wrap(ctx, err, "get file failed")
	}
	fields := make([]infoField, 0, 6)
	fields = append(
		fields,
		infoField{name: "username", value: username.String()},
		infoField{name: "url", value: url.String()},
		infoField{name: "password", value: password.String()},
		infoField{name: "file", value: file.String()},
	)
	metadata, err := readMetadata(ctx, conn, key)
	if err != nil {
		if _, err := fmt.Fprintf(errOut, "Warning: name and description omitted: %v\n", err); err != nil {
			return nil, errors.Wrap(ctx, err, "write warning failed")
		}
		return fields, nil
	}
	return append(
		fields,
		infoField{name: "name", value: metadata.Name.String()},
		infoField{name: "description", value: metadata.Description.String()},
	), nil
}

// writeInfo writes the fields to the given writer. In the default mode it
// writes one aligned "key: value" line per field; in --json mode it writes a
// single JSON object.
func writeInfo(ctx context.Context, out io.Writer, fields []infoField, asJSON bool) error {
	if asJSON {
		object := make(map[string]string, len(fields))
		for _, field := range fields {
			object[field.name] = field.value
		}
		encoded, err := json.Marshal(object)
		if err != nil {
			return errors.Wrapf(ctx, err, "marshal json failed")
		}
		if _, err := fmt.Fprintf(out, "%s\n", encoded); err != nil {
			return errors.Wrapf(ctx, err, "write info failed")
		}
		return nil
	}
	for _, field := range fields {
		value := field.value
		// A multi-line name or description must not forge another field's line.
		// The other fields keep their raw output for compatibility.
		if field.name == "name" || field.name == "description" {
			value = teamvault.OneLine(value)
		}
		if _, err := fmt.Fprintf(out, "%-9s %s\n", field.name+":", value); err != nil {
			return errors.Wrapf(ctx, err, "write info failed")
		}
	}
	return nil
}
