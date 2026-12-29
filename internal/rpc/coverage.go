package rpc

import (
	"strings"

	"github.com/hxc1818/margeleT_Server/pkg/tl"
)

// sessionHandledRootMethods lists the 11 generic {X:Type} invoke wrappers handled directly in pkg/mtproto/session.
var sessionHandledRootMethods = map[string]bool{
	"invokeAfterMsg":                true,
	"invokeAfterMsgs":               true,
	"initConnection":                true,
	"invokeWithLayer":               true,
	"invokeWithoutUpdates":          true,
	"invokeWithMessagesRange":       true,
	"invokeWithTakeout":             true,
	"invokeWithBusinessConnection":  true,
	"invokeWithGooglePlayIntegrity": true,
	"invokeWithApnsSecret":          true,
	"invokeWithReCaptcha":           true,
}

// CoverageReport summarizes implemented RPC handlers against Layer 237 api.tl.
type CoverageReport struct {
	Implemented int
	Total       int
	ByNamespace map[string][2]int // [implemented, total]
}

// Coverage computes exact coverage against tl.AllRPCMethods.
func (r *Router) Coverage() CoverageReport {
	rep := CoverageReport{
		Total:       len(tl.AllRPCMethods),
		ByNamespace: make(map[string][2]int),
	}
	for _, m := range tl.AllRPCMethods {
		ns := "root"
		if idx := strings.IndexByte(m.Name, '.'); idx > 0 {
			ns = m.Name[:idx]
		}
		pair := rep.ByNamespace[ns]
		pair[1]++
		if _, ok := r.handlers[m.ID]; ok || sessionHandledRootMethods[m.Name] {
			rep.Implemented++
			pair[0]++
		}
		rep.ByNamespace[ns] = pair
	}
	return rep
}
