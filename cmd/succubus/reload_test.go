// SPDX-License-Identifier: MIT

package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/goleak"
)

// second is a scenario answering one word on /second.
const second = `id: second
name: "The second of the test"
routes:
  - when: { path: /second }
    goto: one
states:
  one:
    body: "the second set"
`

// reloadCommand is the command reload on the arguments given, writing to the buffer.
func reloadCommand(out *lockedBuffer, args ...string) *cobra.Command {
	cmd := newRootCommand()
	cmd.SetArgs(append([]string{"reload"}, args...))
	cmd.SetOut(out)
	cmd.SetErr(out)
	return cmd
}

func TestReload(t *testing.T) {
	t.Run("a running server reloads and the command prints its answer", func(t *testing.T) {
		f := prepared(t, "")
		served := startServe(t, f)
		t.Cleanup(func() {
			raise(t, syscall.SIGINT)
			require.NoError(t, <-served.ended)
		})
		client := &http.Client{Transport: &http.Transport{DisableKeepAlives: true}}
		t.Cleanup(client.CloseIdleConnections)

		// A second labyrinth stands on the disk; the run answers from it after the reload, and
		// the answer of the run names the count.
		require.NoError(t, os.WriteFile(filepath.Join(f.scenarios, "second.yaml"), []byte(second), 0o600))
		var out lockedBuffer
		require.NoError(t, reloadCommand(&out, "--management", served.management).Execute())
		assert.JSONEq(t, `{"reloaded":true,"scenarios":2}`, out.String())
		res, err := client.Get("http://" + served.catch + "/second")
		require.NoError(t, err)
		body, err := io.ReadAll(res.Body)
		require.NoError(t, err)
		require.NoError(t, res.Body.Close())
		require.Equal(t, http.StatusOK, res.StatusCode)
		assert.Equal(t, "the second set", string(body))
	})

	t.Run("a reload that does not go through is the error of the command, and names what stood in its way", func(t *testing.T) {
		f := prepared(t, "")
		served := startServe(t, f)
		t.Cleanup(func() {
			raise(t, syscall.SIGINT)
			require.NoError(t, <-served.ended)
		})
		path := filepath.Join(f.scenarios, "echo.yaml")
		require.NoError(t, os.WriteFile(path, []byte(strings.Replace(echo, "goto: one", "goto: nowhere", 1)), 0o600))

		var out lockedBuffer
		err := reloadCommand(&out, "--management", served.management).Execute()
		require.Error(t, err)
		assert.ErrorContains(t, err, "500 Internal Server Error")
		assert.ErrorContains(t, err, `"error":`)
		assert.NotContains(t, out.String(), "reloaded")
	})

	t.Run("the address is the one the configuration names, unless the command line states one", func(t *testing.T) {
		// Two listeners stand for the listener of the management of two runs: which of them is
		// asked is the question, and each is asked as the run is: a POST on /reload.
		asked := map[string]int{}
		wrong := 0
		stands := func() string {
			listener := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost || r.URL.Path != "/reload" {
					wrong++
					http.NotFound(w, r)
					return
				}
				asked[r.Host]++
				w.Header().Set("Content-Type", "application/json")
				_, _ = fmt.Fprintf(w, `{"reloaded":true,"scenarios":%d}`+"\n", asked[r.Host])
			}))
			t.Cleanup(listener.Close)
			return listener.Listener.Addr().String()
		}
		inFile, stated := stands(), stands()
		f := prepared(t, "")
		require.NoError(t, os.WriteFile(f.config, []byte("management: { listen: \""+inFile+"\" }\n"), 0o600))

		var fromFile, fromFlag lockedBuffer
		require.NoError(t, reloadCommand(&fromFile, "--config", f.config).Execute())
		assert.JSONEq(t, `{"reloaded":true,"scenarios":1}`, fromFile.String())
		require.NoError(t, reloadCommand(&fromFlag, "--config", f.config, "--management", stated).Execute())
		assert.JSONEq(t, `{"reloaded":true,"scenarios":1}`, fromFlag.String())
		assert.Equal(t, map[string]int{inFile: 1, stated: 1}, asked, "each address is asked once, by the command line that named it")
		assert.Zero(t, wrong)
	})

	t.Run("nobody listening is an error of the command", func(t *testing.T) {
		listener := httptest.NewServer(http.NotFoundHandler())
		address := listener.Listener.Addr().String()
		listener.Close()

		var out lockedBuffer
		err := reloadCommand(&out, "--management", address).Execute()
		require.Error(t, err)
		assert.Empty(t, out.String())
	})

	goleak.VerifyNone(t)
}
