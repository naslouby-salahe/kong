package kong_test

import (
	"testing"

	"github.com/alecthomas/assert/v2"
)

func TestNestedDefaultCommand(t *testing.T) {
	var cli struct {
		Server struct {
			Start struct {
				Port int
			} `cmd:"" default:"withargs"`
			Stop struct{} `cmd:""`
		} `cmd:"" default:"withargs"`
		Other struct{} `cmd:""`
	}
	p := mustNew(t, &cli)

	for _, args := range [][]string{{}, {"server"}, {"--port=1"}, {"server", "--port=1"}} {
		kctx, err := p.Parse(args)
		assert.NoError(t, err, "%q", args)
		assert.Equal(t, "server start", kctx.Command(), "%q", args)
	}
	assert.Equal(t, 1, cli.Server.Start.Port)

	_, err := p.Parse([]string{"--port=1", "other"})
	assert.EqualError(t, err, `flag --port applies to the default command "server", not "other"`)
}
