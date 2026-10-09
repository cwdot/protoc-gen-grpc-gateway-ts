package generator

import (
	"testing"

	"github.com/cwdot/protoc-gen-grpc-gateway-ts/data"
	"github.com/cwdot/protoc-gen-grpc-gateway-ts/registry"
	"github.com/stretchr/testify/require"
)

func TestRenderURL(t *testing.T) {
	t.Run("FlatPathParamStaysFlat", func(t *testing.T) {
		r := &registry.Registry{}
		got := renderURL(r)(data.Method{
			URL:        "/api/v1/assets/{asset_id}",
			HTTPMethod: "DELETE",
		})
		require.Equal(t, `/api/v1/assets/${req["assetId"]}`, got)
	})

	t.Run("NestedPathParamUsesOptionalChaining", func(t *testing.T) {
		r := &registry.Registry{}
		got := renderURL(r)(data.Method{
			URL:        "/api/v1/assets/{asset.asset_id}",
			HTTPMethod: "PATCH",
		})
		require.Equal(t, `/api/v1/assets/${req["asset"]?.["assetId"]}`, got)
	})

	t.Run("TwoNestedPathParamsFromSameMessage", func(t *testing.T) {
		r := &registry.Registry{}
		got := renderURL(r)(data.Method{
			URL:        "/api/v1/assets/{schema.asset_id}/schemas/{schema.schema_id}",
			HTTPMethod: "PATCH",
		})
		require.Equal(t, `/api/v1/assets/${req["schema"]?.["assetId"]}/schemas/${req["schema"]?.["schemaId"]}`, got)
	})

	t.Run("DeeplyNestedPathParam", func(t *testing.T) {
		r := &registry.Registry{}
		got := renderURL(r)(data.Method{
			URL:        "/api/v1/items/{wrapper.inner.item_id}",
			HTTPMethod: "DELETE",
		})
		require.Equal(t, `/api/v1/items/${req["wrapper"]?.["inner"]?.["itemId"]}`, got)
	})

	t.Run("GetRequestExcludesTopLevelFieldFromQueryParams", func(t *testing.T) {
		r := &registry.Registry{}
		got := renderURL(r)(data.Method{
			URL:        "/api/v1/assets/{asset.asset_id}",
			HTTPMethod: "GET",
		})
		require.Equal(t, `/api/v1/assets/${req["asset"]?.["assetId"]}?${fm.renderURLSearchParams(req, ["asset"])}`, got)
	})

	t.Run("UseProtoNamesKeepsSnakeCase", func(t *testing.T) {
		r := &registry.Registry{UseProtoNames: true}
		got := renderURL(r)(data.Method{
			URL:        "/api/v1/assets/{asset.asset_id}",
			HTTPMethod: "PATCH",
		})
		require.Equal(t, `/api/v1/assets/${req["asset"]?.["asset_id"]}`, got)
	})
}

func TestBuildInitReq(t *testing.T) {
	tests := []struct {
		name     string
		registry *registry.Registry
		body     *string
		want     string
	}{
		{
			name:     "SnakeCaseBodyUnchangedByDefault",
			registry: &registry.Registry{},
			body:     strPtr("action_set"),
			want:     `method: "POST", body: JSON.stringify(req["action_set"], fm.replacer)`,
		},
		{
			name:     "SnakeCaseBodyCamelCased",
			registry: &registry.Registry{CamelCaseHTTPBody: true},
			body:     strPtr("action_set"),
			want:     `method: "POST", body: JSON.stringify(req["actionSet"], fm.replacer)`,
		},
		{
			name:     "SnakeCaseBodyWithUseProtoNamesUnchanged",
			registry: &registry.Registry{CamelCaseHTTPBody: true, UseProtoNames: true},
			body:     strPtr("action_set"),
			want:     `method: "POST", body: JSON.stringify(req["action_set"], fm.replacer)`,
		},
		{
			name:     "SingleWordBody",
			registry: &registry.Registry{CamelCaseHTTPBody: true},
			body:     strPtr("set"),
			want:     `method: "POST", body: JSON.stringify(req["set"], fm.replacer)`,
		},
		{
			name:     "StarBodySendsWholeRequest",
			registry: &registry.Registry{CamelCaseHTTPBody: true},
			body:     strPtr("*"),
			want:     `method: "POST", body: JSON.stringify(req, fm.replacer)`,
		},
		{
			name:     "NilBodySendsWholeRequest",
			registry: &registry.Registry{CamelCaseHTTPBody: true},
			want:     `method: "POST", body: JSON.stringify(req, fm.replacer)`,
		},
		{
			name:     "EmptyBodyOmitted",
			registry: &registry.Registry{CamelCaseHTTPBody: true},
			body:     strPtr(""),
			want:     `method: "POST"`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := buildInitReq(tt.registry)(data.Method{
				HTTPMethod:      "POST",
				HTTPRequestBody: tt.body,
			})
			require.Equal(t, tt.want, got)
		})
	}
}

func strPtr(s string) *string {
	return &s
}
