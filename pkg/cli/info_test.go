// Copyright (c) 2016-2026 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package cli_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/Seibert-Data/teamvault-cli/v5/pkg/cli"
)

var _ = Describe("name, description and info against a server", func() {
	const sentinel = "sentinel-password"

	var (
		server      *httptest.Server
		paths       []string
		description string
		stdout      *bytes.Buffer
		stderr      *bytes.Buffer
	)

	BeforeEach(func() {
		GinkgoT().Setenv("HOME", GinkgoT().TempDir())
		GinkgoT().Setenv("STAGING", "")
		GinkgoT().Setenv("CACHE", "")
		paths = nil
		description = "used by release.yml"
		stdout = &bytes.Buffer{}
		stderr = &bytes.Buffer{}
		server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			paths = append(paths, r.URL.Path)
			response := map[string]string{"password": sentinel, "file": "file-content"}
			if r.URL.Path == "/api/secrets/AbC123/" {
				response = map[string]string{
					"name":        "my secret",
					"username":    "alice",
					"url":         "https://example.com",
					"description": description,
					"current_revision": fmt.Sprintf(
						"http://%s/api/secret-revisions/AbC123/",
						r.Host,
					),
				}
			}
			_ = json.NewEncoder(w).Encode(response)
		}))
		DeferCleanup(server.Close)
	})

	run := func(args ...string) error {
		cmd := cli.NewRootCommand(context.Background())
		cmd.SetArgs(append([]string{
			"--teamvault-config", filepath.Join(GinkgoT().TempDir(), "absent.json"),
			"--teamvault-url", server.URL,
			"--teamvault-user", "user",
			"--teamvault-pass", "pass",
		}, args...))
		cmd.SetOut(stdout)
		cmd.SetErr(stderr)
		return cmd.Execute()
	}

	DescribeTable("never requests or prints the password",
		func(expected string, args ...string) {
			Expect(run(args...)).To(Succeed())
			Expect(stdout.String()).To(Equal(expected))
			Expect(paths).To(Equal([]string{"/api/secrets/AbC123/"}))
			Expect(stdout.String() + stderr.String()).NotTo(ContainSubstring(sentinel))
		},
		Entry("name", "my secret", "name", "AbC123"),
		Entry("name --json", `{"name":"my secret"}`+"\n", "name", "AbC123", "--json"),
		Entry("description", "used by release.yml", "description", "AbC123"),
		Entry("description --json", `{"description":"used by release.yml"}`+"\n",
			"description", "AbC123", "--json"),
		Entry(
			"info --metadata-only",
			"username: alice\nurl:      https://example.com\nname:     my secret\ndescription: used by release.yml\n",
			"info",
			"AbC123",
			"--metadata-only",
		),
		Entry(
			"info --metadata-only --json",
			`{"description":"used by release.yml","name":"my secret","url":"https://example.com","username":"alice"}`+"\n",
			"info",
			"AbC123",
			"--metadata-only",
			"--json",
		),
	)

	It("info keeps its existing lines first and adds name and description", func() {
		Expect(run("info", "AbC123")).To(Succeed())
		Expect(stdout.String()).To(Equal(
			"username: alice\nurl:      https://example.com\npassword: sentinel-password\nfile:     file-content\n" +
				"name:     my secret\ndescription: used by release.yml\n",
		))
		Expect(paths).To(ContainElement("/api/secret-revisions/AbC123/data"))
	})

	It("info --json keeps its existing keys and adds name and description", func() {
		Expect(run("info", "AbC123", "--json")).To(Succeed())
		Expect(stdout.String()).To(MatchJSON(`{
			"username": "alice", "url": "https://example.com",
			"password": "sentinel-password", "file": "file-content",
			"name": "my secret", "description": "used by release.yml"
		}`))
	})

	It("description keeps line breaks raw, info collapses them", func() {
		description = "first\npassword: forged"
		Expect(run("description", "AbC123")).To(Succeed())
		Expect(stdout.String()).To(Equal(description))
		stdout.Reset()
		Expect(run("info", "AbC123", "--metadata-only")).To(Succeed())
		Expect(stdout.String()).To(HaveSuffix("description: first password: forged\n"))
	})

	Context("with --cache and an unreachable server", func() {
		BeforeEach(func() {
			Expect(run("info", "AbC123", "--cache")).To(Succeed())
			stdout.Reset()
			server.Close()
		})

		It("info still prints the cached fields and warns about the others", func() {
			Expect(run("info", "AbC123", "--cache", "--json")).To(Succeed())
			Expect(stdout.String()).To(MatchJSON(`{
				"username": "alice", "url": "https://example.com",
				"password": "sentinel-password", "file": "file-content"
			}`))
			Expect(stderr.String()).To(ContainSubstring("name and description omitted"))
		})

		It("description and --metadata-only fail instead of answering from a cache", func() {
			Expect(run("description", "AbC123", "--cache")).NotTo(Succeed())
			Expect(run("info", "AbC123", "--cache", "--metadata-only")).NotTo(Succeed())
			Expect(strings.TrimSpace(stdout.String())).To(BeEmpty())
		})
	})
})
