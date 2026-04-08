package main

import (
	"context"
	"log"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/danifr/terraform-provider-cidrsubtract/internal/provider"
)

func main() {
	err := providerserver.Serve(context.Background(), provider.New, providerserver.ServeOpts{
		Address: "registry.terraform.io/danifr/cidrsubtract",
	})
	if err != nil {
		log.Fatal(err)
	}
}
