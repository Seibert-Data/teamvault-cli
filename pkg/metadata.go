// Copyright (c) 2016-2026 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package teamvault

import "context"

// Name is the display name of a TeamVault secret.
type Name string

// String returns the string representation of the Name.
func (n Name) String() string {
	return string(n)
}

// Description is the free-text description of a TeamVault secret.
type Description string

// String returns the string representation of the Description.
func (d Description) String() string {
	return string(d)
}

// Metadata is everything about a secret that can be read without its value. It
// deliberately has no password or file field.
type Metadata struct {
	Name        Name        `json:"name"`
	Username    User        `json:"username"`
	Url         Url         `json:"url"`
	Description Description `json:"description"`
}

//counterfeiter:generate -o mocks/metadata_reader.go --fake-name MetadataReader . MetadataReader

// MetadataReader reads a secret's metadata without requesting its password or
// file. Every Connector this package creates implements it. It is separate from
// Connector so that adding it does not break external Connector implementations;
// obtain it with a type assertion.
type MetadataReader interface {
	Metadata(ctx context.Context, key Key) (Metadata, error)
}
