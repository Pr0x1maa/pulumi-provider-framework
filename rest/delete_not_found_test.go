package rest

import (
	"context"
	"net/http"
	"strconv"
	"testing"

	pulschemaPkg "github.com/cloudy-sky-software/pulschema/pkg"
	"github.com/cloudy-sky-software/pulumi-provider-framework/rest/rest_test"
	pulumirpc "github.com/pulumi/pulumi/sdk/v3/proto/go"
	"github.com/stretchr/testify/require"
)

type testDeleteNotFoundPolicy struct {
	*fakeProviderCallback
	allowedToken string
	postDelete   bool
}

func (p *testDeleteNotFoundPolicy) AllowNotFoundOnDelete(resourceTypeToken string) bool {
	return resourceTypeToken == p.allowedToken
}

func (p *testDeleteNotFoundPolicy) OnPostDelete(context.Context, *pulumirpc.DeleteRequest) error {
	p.postDelete = true
	return nil
}

func TestDeleteNotFoundPolicy(t *testing.T) {
	ctx := context.Background()
	token := GetResourceTypeToken(rest_test.MyResourceURN)
	for _, tc := range []struct {
		name         string
		statusCode   int
		allowedToken string
		wantSuccess  bool
	}{
		{"legacy callback rejects 404", http.StatusNotFound, "", false},
		{"matching resource accepts 404", http.StatusNotFound, token, true},
		{"different resource rejects 404", http.StatusNotFound, "example:index:Other", false},
		{"matching resource still rejects 403", http.StatusForbidden, token, false},
		{"standard success still works", http.StatusNoContent, token, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var requests []*http.Request
			var bodies []map[string]any
			server := recordingServer(t, tc.statusCode, "", &requests, &bodies)
			provider := makeTestGenericProviderWithOpts(ctx, t, server, nil, true).(*Provider)
			policy := &testDeleteNotFoundPolicy{
				fakeProviderCallback: &fakeProviderCallback{},
				allowedToken:         tc.allowedToken,
			}
			if tc.allowedToken != "" {
				provider.providerCallback = policy
			}
			props := marshalPropertyMap(t, map[string]any{
				"id":            rest_test.FakeID,
				resourceIDParam: rest_test.FakeID,
				pulschemaPkg.QueryParamsPropName: map[string]any{
					pulschemaPkg.QueryParamsOpDelete: map[string]any{forceParam: true},
				},
			})
			_, err := provider.Delete(ctx, &pulumirpc.DeleteRequest{
				Id:         rest_test.FakeID,
				Urn:        rest_test.MyResourceURN,
				Properties: props,
				OldInputs:  props,
			})
			require.Len(t, requests, 1, "Delete returned: %v", err)
			require.Equal(t, http.MethodDelete, requests[0].Method)
			if tc.wantSuccess {
				require.NoError(t, err)
				require.True(t, policy.postDelete)
			} else {
				require.ErrorContains(t, err, "got "+strconv.Itoa(tc.statusCode))
				require.False(t, policy.postDelete)
			}
		})
	}
}
