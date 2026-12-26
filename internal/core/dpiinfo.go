package core

import (
	"path"

	"github.com/hashcott/ghostline/internal/app"
	"github.com/hashcott/ghostline/internal/dpi"
	"github.com/hashcott/ghostline/internal/dpi/spoofdpi"
	"github.com/hashcott/ghostline/internal/store"
)

// dpiInfo describes this OS's engines and packet capture for the DPI page.
func dpiInfo(engines []dpi.Engine, ic dpi.InterceptorInfo) app.DPIInfo {
	info := app.DPIInfo{
		Engines:         []app.DPIEngineInfo{},
		Mechanism:       ic.Mechanism,
		AVExclusions:    ic.AVExclusions,
		ScopeLocked:     ic.ScopeLocked,
		HasAutoHostlist: ic.HasAutoHostlist,
	}
	for _, e := range engines {
		info.Engines = append(info.Engines, app.DPIEngineInfo{ID: e.ID(), Exe: path.Base(e.Exe())})
		if e.ID() == store.EngineSpoofDPI {
			for _, g := range spoofdpi.Groups() {
				info.Groups = append(info.Groups, app.DPIDomainGroup{
					ID:      g.ID,
					Name:    g.Name,
					Domains: g.Domains,
				})
			}
		}
	}
	return info
}
