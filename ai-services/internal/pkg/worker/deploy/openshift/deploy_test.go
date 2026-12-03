package openshift

import (
	"testing"

	"github.com/project-ai-services/ai-services/internal/pkg/cli/templates"
	workerconstants "github.com/project-ai-services/ai-services/internal/pkg/worker/constants"
	workertypes "github.com/project-ai-services/ai-services/internal/pkg/worker/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeTemplates records the CLI overrides prepareValues passes to LoadValues.
type fakeTemplates struct {
	templates.Template
	overrides map[string]string
}

func (f *fakeTemplates) LoadValues(_ string, _ []string, cliOverrides map[string]string) (map[string]interface{}, error) {
	f.overrides = cliOverrides

	return map[string]interface{}{}, nil
}

func TestPrepareValues(t *testing.T) {
	t.Run("a remote worker enables its Caddy", func(t *testing.T) {
		tp := &fakeTemplates{}

		_, err := prepareValues(tp, workertypes.OpenshiftWorkerOptions{
			WorkerConnectionOptions: workertypes.WorkerConnectionOptions{
				Token:       "w1.tok",
				GatewayAddr: "catalog-worker-gateway-ns.apps.example.com:443",
			},
			CaddyEnabled: true,
		})

		require.NoError(t, err)
		assert.Equal(t, "true", tp.overrides[workerconstants.ArgParamCaddyEnabled])
		assert.Equal(t, "w1.tok", tp.overrides[workerconstants.ArgParamWorkerToken])
		assert.Equal(t, "w1", tp.overrides[workerconstants.ArgParamWorkerName], "the name comes from the token")
		assert.Len(t, tp.overrides, 4, "the token, gateway address, caddy.enabled and worker name: no domain")
	})

	t.Run("the local worker has no Caddy", func(t *testing.T) {
		tp := &fakeTemplates{}

		_, err := prepareValues(tp, workertypes.OpenshiftWorkerOptions{
			WorkerConnectionOptions: workertypes.WorkerConnectionOptions{
				Token:       "w1.tok",
				GatewayAddr: "catalog-worker-gateway-ns.apps.example.com:443",
			},
		})

		require.NoError(t, err)
		// Must not be passed at all: a "false" string override is truthy in the chart's `if`, which
		// would render the Caddy resources (and collide with the control plane's) for the local worker.
		assert.NotContains(t, tp.overrides, workerconstants.ArgParamCaddyEnabled)
	})
}

func TestPrepareValuesTokenWithoutName(t *testing.T) {
	_, err := prepareValues(&fakeTemplates{}, workertypes.OpenshiftWorkerOptions{
		WorkerConnectionOptions: workertypes.WorkerConnectionOptions{Token: "tok"},
		CaddyEnabled:            true,
	})

	require.Error(t, err, "a token without a name cannot build the Route subdomain")
}
