package generator

import (
	"testing"

	"github.com/grpc-ecosystem/protoc-gen-grpc-gateway-ts/data"
	"github.com/grpc-ecosystem/protoc-gen-grpc-gateway-ts/registry"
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
