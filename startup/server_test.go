package startup_test

import (
	"testing"

	"code.cloudfoundry.org/app-autoscaler/src/autoscaler/startup"
	"code.cloudfoundry.org/lager/v3"
	"github.com/tedsuo/ifrit"
)

func TestApplicationServerConstructsOnlySelectedListener(t *testing.T) {
	for _, tc := range []struct {
		name string
		vcap string
		want string
	}{
		{name: "native integration", want: "native"},
		{name: "CF", vcap: "{}", want: "cf"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("VCAP_APPLICATION", tc.vcap)
			calls := map[string]int{}
			builder := func(name string) startup.ServerBuilder {
				return startup.Server(name, func() (ifrit.Runner, error) {
					calls[name]++
					return nil, nil
				})
			}
			selected := startup.ApplicationServer(builder("native"), builder("cf"))
			if len(calls) != 0 {
				t.Fatal("listener constructed before selection")
			}
			members := startup.CreateServers([]startup.ServerBuilder{selected}, lager.NewLogger("test"))
			if len(members) != 1 || members[0].Name != tc.want || calls[tc.want] != 1 || len(calls) != 1 {
				t.Fatalf("wrong listener constructed: members=%v calls=%v", members, calls)
			}
		})
	}
}
