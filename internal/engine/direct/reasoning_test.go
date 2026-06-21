package direct

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCodexReasoningFor(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		effort     string
		wantNil    bool
		wantEffort string
	}{
		{name: "none is fast mode", effort: "none", wantEffort: "none"},
		{name: "low", effort: "low", wantEffort: "low"},
		{name: "high", effort: "high", wantEffort: "high"},
		{name: "xhigh", effort: "xhigh", wantEffort: "xhigh"},
		{name: "case insensitive", effort: "HIGH", wantEffort: "high"},
		{name: "empty omits reasoning", effort: "", wantNil: true},
		{name: "unknown omits reasoning", effort: "turbo", wantNil: true},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := codexReasoningFor(tt.effort)
			if tt.wantNil {
				assert.Nil(t, got)
				return
			}
			require.NotNil(t, got)
			assert.Equal(t, tt.wantEffort, got.Effort)
		})
	}
}

// TestCodexRequestOmitsReasoningWhenEmpty guards that a request built with no
// effort serializes without a reasoning field, so the model keeps its default.
func TestCodexRequestReasoningSerialization(t *testing.T) {
	t.Parallel()

	withEffort := codexRequest{Model: "gpt-5.5", Reasoning: codexReasoningFor("none")}
	b, err := json.Marshal(withEffort)
	require.NoError(t, err)
	assert.Contains(t, string(b), `"reasoning":{"effort":"none"}`)

	noEffort := codexRequest{Model: "gpt-5.5", Reasoning: codexReasoningFor("")}
	b, err = json.Marshal(noEffort)
	require.NoError(t, err)
	assert.NotContains(t, string(b), "reasoning", "empty effort must omit the reasoning field")
}

func TestCodexServiceTier(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "priority", codexServiceTier(true), "fast mode requests the priority tier")
	assert.Equal(t, "", codexServiceTier(false), "default omits service_tier")
}

// TestCodexRequestServiceTierSerialization confirms fast mode adds the
// service_tier field (priority) and is independent of reasoning effort, while
// the default omits it entirely so the account tier applies.
func TestCodexRequestServiceTierSerialization(t *testing.T) {
	t.Parallel()

	// Fast mode keeps full reasoning effort AND requests priority - the two are
	// orthogonal: same model and thinking, just generated faster at higher cost.
	fast := codexRequest{
		Model:       "gpt-5.5",
		Reasoning:   codexReasoningFor("high"),
		ServiceTier: codexServiceTier(true),
	}
	b, err := json.Marshal(fast)
	require.NoError(t, err)
	assert.Contains(t, string(b), `"service_tier":"priority"`)
	assert.Contains(t, string(b), `"effort":"high"`, "fast mode must not weaken reasoning effort")

	off := codexRequest{Model: "gpt-5.5", ServiceTier: codexServiceTier(false)}
	b, err = json.Marshal(off)
	require.NoError(t, err)
	assert.NotContains(t, string(b), "service_tier", "fast mode off must omit service_tier")
}

func TestOpenrouterReasoningFor(t *testing.T) {
	t.Parallel()

	// "none" disables reasoning via enabled=false rather than an effort string.
	none := openrouterReasoningFor("none")
	require.NotNil(t, none)
	require.NotNil(t, none.Enabled)
	assert.False(t, *none.Enabled)
	assert.Empty(t, none.Effort)

	med := openrouterReasoningFor("medium")
	require.NotNil(t, med)
	assert.Equal(t, "medium", med.Effort)
	assert.Nil(t, med.Enabled)

	assert.Nil(t, openrouterReasoningFor(""), "empty effort omits reasoning")
	assert.Nil(t, openrouterReasoningFor("bogus"), "unknown effort omits reasoning")
}
