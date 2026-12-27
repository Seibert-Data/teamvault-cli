// Copyright (c) 2016-2026 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package teamvault_test

import (
	"context"
	"net/http"

	libhttp "github.com/bborbe/http"
	libtime "github.com/bborbe/time"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/ghttp"

	teamvault "github.com/Seibert-Data/teamvault-cli/v5/pkg"
	"github.com/Seibert-Data/teamvault-cli/v5/pkg/mocks"
)

var _ = Describe("MetadataReader", func() {
	var ctx context.Context
	var server *ghttp.Server
	var remote teamvault.Connector
	expected := teamvault.Metadata{
		Name:        "my secret",
		Username:    "alice",
		Url:         "https://example.com",
		Description: "used by release.yml",
	}

	BeforeEach(func() {
		ctx = context.Background()
		server = ghttp.NewServer()
		DeferCleanup(server.Close)
		remote = teamvault.NewRemoteConnector(
			libhttp.CreateDefaultHttpClient(),
			teamvault.Url(server.URL()),
			teamvault.User("user"),
			teamvault.Password("pass"),
			libtime.NewCurrentDateTime(),
		)
	})

	read := func(conn teamvault.Connector) (teamvault.Metadata, error) {
		reader, ok := conn.(teamvault.MetadataReader)
		Expect(ok).To(BeTrue())
		return reader.Metadata(ctx, "AbC123")
	}

	DescribeTable("reads all metadata with one detail request",
		func(wrap func(teamvault.Connector) teamvault.Connector) {
			server.AppendHandlers(ghttp.CombineHandlers(
				ghttp.VerifyRequest(http.MethodGet, "/api/secrets/AbC123/"),
				ghttp.VerifyBasicAuth("user", "pass"),
				ghttp.RespondWithJSONEncoded(http.StatusOK, map[string]any{
					"name":        "my secret",
					"username":    "alice",
					"url":         "https://example.com",
					"description": "used by release.yml",
				}),
			))
			metadata, err := read(wrap(remote))
			Expect(err).NotTo(HaveOccurred())
			Expect(metadata).To(Equal(expected))
			Expect(server.ReceivedRequests()).To(HaveLen(1))
		},
		Entry("remote", func(c teamvault.Connector) teamvault.Connector { return c }),
		Entry("cache", teamvault.NewCacheConnector),
		Entry("disk fallback", teamvault.NewDiskFallbackConnector),
	)

	It("returns the server error", func() {
		server.AppendHandlers(ghttp.RespondWith(http.StatusNotFound, ""))
		_, err := read(remote)
		Expect(err).To(HaveOccurred())
	})

	It("reads dummy metadata", func() {
		metadata, err := read(teamvault.NewDummyConnector())
		Expect(err).NotTo(HaveOccurred())
		Expect(metadata.Name.String()).To(Equal("AbC123-name"))
		Expect(metadata.Description.String()).To(Equal("AbC123-description"))
	})

	DescribeTable("fails when the wrapped connector cannot read metadata",
		func(wrap func(teamvault.Connector) teamvault.Connector) {
			_, err := read(wrap(&mocks.Connector{}))
			Expect(err).To(MatchError(ContainSubstring("cannot read metadata")))
		},
		Entry("cache", teamvault.NewCacheConnector),
		Entry("disk fallback", teamvault.NewDiskFallbackConnector),
	)
})
