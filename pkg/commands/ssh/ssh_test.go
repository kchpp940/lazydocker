package ssh

import (
	"context"
	"io"
	"os/exec"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSSHHandlerMaybeCreateSSHTunnel(t *testing.T) {
	type scenario struct {
		testName                 string
		dockerHost               string
		expectedEffectiveHost    string
		expectedDialContextCount int
		expectedStartCmdCount    int
	}

	scenarios := []scenario{
		{
			testName:                 "No docker host set",
			dockerHost:               "",
			expectedEffectiveHost:    "",
			expectedDialContextCount: 0,
			expectedStartCmdCount:    0,
		},
		{
			testName:                 "Docker host set with https scheme",
			dockerHost:               "https://myhost.com",
			expectedEffectiveHost:    "https://myhost.com",
			expectedStartCmdCount:    0,
			expectedDialContextCount: 0,
		},
		{
			testName:                 "Docker host set with ssh scheme",
			dockerHost:               "ssh://myhost@192.168.5.178",
			expectedEffectiveHost:    "unix:///tmp/lazydocker-ssh-tunnel-12345/dockerhost.sock",
			expectedStartCmdCount:    1,
			expectedDialContextCount: 1,
		},
	}

	for _, s := range scenarios {
		s := s
		t.Run(s.testName, func(t *testing.T) {
			tempDir := func(dir string, pattern string) (string, error) {
				assert.Equal(t, "/tmp", dir)
				assert.Equal(t, "lazydocker-sshtunnel-", pattern)

				return "/tmp/lazydocker-ssh-tunnel-12345", nil
			}

			startCmdCount := 0
			startCmd := func(cmd *exec.Cmd) error {
				assert.EqualValues(t, []string{"ssh", "-L", "/tmp/lazydocker-ssh-tunnel-12345/dockerhost.sock:/var/run/docker.sock", "192.168.5.178", "-N"}, cmd.Args)

				startCmdCount++

				return nil
			}

			dialContextCount := 0
			dialContext := func(ctx context.Context, network string, address string) (io.Closer, error) {
				assert.Equal(t, "unix", network)
				assert.Equal(t, "/tmp/lazydocker-ssh-tunnel-12345/dockerhost.sock", address)

				dialContextCount++

				return noopCloser{}, nil
			}

			handler := &SSHHandler{
				oSCommand: &fakeCmdKiller{},

				dialContext: dialContext,
				startCmd:    startCmd,
				tempDir:     tempDir,
			}

			closer, effectiveHost, err := handler.MaybeCreateSSHTunnel(s.dockerHost)
			assert.NoError(t, err)
			assert.Equal(t, s.expectedEffectiveHost, effectiveHost)
			assert.NotNil(t, closer)

			assert.Equal(t, s.expectedDialContextCount, dialContextCount)
			assert.Equal(t, s.expectedStartCmdCount, startCmdCount)
		})
	}
}

type fakeCmdKiller struct{}

func (self *fakeCmdKiller) Kill(cmd *exec.Cmd) error {
	return nil
}

func (self *fakeCmdKiller) PrepareForChildren(cmd *exec.Cmd) {}
