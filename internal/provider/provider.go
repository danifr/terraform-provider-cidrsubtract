package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/function"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// Ensure interfaces are satisfied at compile time.
var (
	_ provider.Provider              = (*CidrSubtractProvider)(nil)
	_ provider.ProviderWithFunctions = (*CidrSubtractProvider)(nil)
)

// CidrSubtractProvider implements a Terraform provider that exposes the
// cidrsubtract provider-defined function. It has no configuration, resources,
// or data sources.
type CidrSubtractProvider struct{}

func (p *CidrSubtractProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "cidrsubtract"
}

func (p *CidrSubtractProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{}
}

func (p *CidrSubtractProvider) Configure(_ context.Context, _ provider.ConfigureRequest, _ *provider.ConfigureResponse) {
}

func (p *CidrSubtractProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{}
}

func (p *CidrSubtractProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{}
}

func (p *CidrSubtractProvider) Functions(_ context.Context) []func() function.Function {
	return []func() function.Function{
		NewCidrSubtractFunction,
	}
}

// New returns a new provider.Provider instance for use with providerserver.Serve.
func New() provider.Provider {
	return &CidrSubtractProvider{}
}
