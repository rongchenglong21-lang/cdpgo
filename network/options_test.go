package network

import (
	"testing"

	"github.com/rongchenglong21-lang/cdpgo/match"
	"github.com/rongchenglong21-lang/cdpgo/tab"
)

func TestValidateListenArgs(t *testing.T) {
	if err := validateListenArgs(nil, match.Prefix("/"), defaultOpts()); err == nil {
		t.Fatal("nil tab must be rejected")
	}

	o := defaultOpts()
	o.bufferSize = -1
	if err := validateListenArgs(&tab.CdpTab{}, match.Prefix("/"), o); err == nil {
		t.Fatal("negative buffer must be rejected")
	}
}
