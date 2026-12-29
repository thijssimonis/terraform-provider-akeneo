// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package main

import (
	"context"
	"flag"
	"log"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/thijssimonis/terraform-provider-akeneo/internal/provider"
)

var (
	// these will be set by the goreleaser configuration
	// to appropriate values for the compiled binary.
	version string = "dev"

	// goreleaser can pass other information to the main package, such as the specific commit
	// https://goreleaser.com/cookbooks/using-main.version/
	commit string = ""
)

func main() {
	var debug bool

	flag.BoolVar(&debug, "debug", false, "set to true to run the provider with support for debuggers like delve")
	flag.Parse()

	// commit is set by goreleaser and kept so the linker flag has a symbol.
	_ = commit

	opts := providerserver.ServeOpts{
		Address: "registry.terraform.io/thijssimonis/akeneo",
		Debug:   debug,
	}

	err := providerserver.Serve(context.Background(), provider.New(version), opts)

	if err != nil {
		log.Fatal(err.Error())
	}
}

//TODO: move all of my additions to the go-akeneo
//TODO: figure out how to get out more validation debug data out of akeneo
//TODO: maybe add some more helpful descriptions if akeneo returns validation failed error
//TODO: add channels and some other resources?
