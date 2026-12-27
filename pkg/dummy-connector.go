// Copyright (c) 2016-2025 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package teamvault

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
)

type dummyConnector struct {
}

// NewDummyConnector creates a new Connector that returns deterministic dummy values for testing.
func NewDummyConnector() Connector {
	return &dummyConnector{}
}

func (t *dummyConnector) Password(ctx context.Context, key Key) (Password, error) {
	h := sha256.New()
	h.Write([]byte(key + "-password"))
	result := base64.URLEncoding.EncodeToString(h.Sum(nil))
	return Password(result), nil
}

func (t *dummyConnector) User(ctx context.Context, key Key) (User, error) {
	return User(key.String()), nil
}

func (t *dummyConnector) Url(ctx context.Context, key Key) (Url, error) {
	h := sha256.New()
	h.Write([]byte(key + "-url"))
	result := base64.URLEncoding.EncodeToString(h.Sum(nil))
	return Url(result), nil
}

func (t *dummyConnector) File(ctx context.Context, key Key) (File, error) {
	result := base64.URLEncoding.EncodeToString([]byte(key + "-file"))
	return File(result), nil
}

func (t *dummyConnector) Metadata(ctx context.Context, key Key) (Metadata, error) {
	user, err := t.User(ctx, key)
	if err != nil {
		return Metadata{}, err
	}
	url, err := t.Url(ctx, key)
	if err != nil {
		return Metadata{}, err
	}
	return Metadata{
		Name:        Name(key + "-name"),
		Username:    user,
		Url:         url,
		Description: Description(key + "-description"),
	}, nil
}

func (t *dummyConnector) Search(ctx context.Context, search string) ([]SearchResult, error) {
	return nil, nil
}
