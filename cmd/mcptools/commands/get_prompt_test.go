package commands

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
)

func TestPromptCommandsSendArguments(t *testing.T) {
	for _, tc := range []struct {
		name   string
		cmd    *cobra.Command
		target string
	}{
		{"get-prompt", GetPromptCmd(), "resource_prompt"},
		{"call", CallCmd(), "prompt:resource_prompt"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			oldParams, oldFormat := ParamsString, FormatOption
			t.Cleanup(func() { ParamsString, FormatOption = oldParams, oldFormat })
			called := false
			t.Cleanup(setupMockClient(func(method string, params any) (map[string]any, error) {
				called = true
				require.Equal(t, "prompts/get", method)
				require.Equal(t, map[string]any{
					"name":      "resource_prompt",
					"arguments": map[string]any{"resourceId": "042", "label": ""},
				}, ConvertJSONToMap(params))
				return map[string]any{"messages": []any{}}, nil
			}))
			tc.cmd.SetOut(new(bytes.Buffer))
			tc.cmd.SetArgs([]string{tc.target, "--params", `{"resourceId":"042","label":""}`, "-f", "json", "server"})
			require.NoError(t, tc.cmd.Execute())
			require.True(t, called)
		})
	}
}

func TestPromptRejectsNonStringArgument(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/call", strings.NewReader(
		`{"type":"prompt","name":"resource_prompt","params":{"resourceId":42}}`,
	))
	response := httptest.NewRecorder()
	handleCall(&MCPClientCache{mutex: new(sync.Mutex)})(response, req)
	require.Equal(t, http.StatusBadRequest, response.Code)
	require.Contains(t, response.Body.String(), "resourceId")
}
