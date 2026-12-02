package fluentcmd

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"

	"rn.m.vo7.io/vo7io/m/gocl/appmeta/info"
	"rn.m.vo7.io/vo7io/m/gocl/diag/attrname"
	"rn.m.vo7.io/vo7io/m/gocl/diag/prometric"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
)

//nolint:gochecknoglobals
var (
	appCmdInfoGaugeVec = promauto.
				With(prometric.DefaultRegistrer()).
				NewGaugeVec(
			prometheus.GaugeOpts{
				Namespace: prometric.MetricsNamespaceName(true),
				Subsystem: prometric.CLMetricsSubsystemName("app"),
				Name:      "cmd_info",
				Help:      "build info about running Go app command",
			},
			[]string{
				attrname.AppName.String(),
				attrname.AppVersion.String(),
				attrname.AppCmdName.String(),
			})

	appCmdExitStatusGaugeVec = promauto.
					With(prometric.DefaultRegistrer()).
					NewGaugeVec(
			prometheus.GaugeOpts{
				Namespace: prometric.MetricsNamespaceName(true),
				Subsystem: prometric.CLMetricsSubsystemName("app"),
				Name:      "cmd_exit_status",
				Help:      "indicates Go app command exit status",
			},
			[]string{
				attrname.AppName.String(),
				attrname.AppVersion.String(),
				attrname.AppCmdName.String(),
				attrname.Status.String(),
			})
)

func registerAppCmdInfo() {
	appCmdInfoGaugeVec.
		WithLabelValues(info.Name(), info.Version().String(), info.CmdName()).
		Set(1)
}

func registerAppCmdExitStatus(cmdErr error) {
	appCmdExitStatusGaugeVec.
		WithLabelValues(
			info.Name(),
			info.Version().String(),
			info.CmdName(),
			errs.TranslateStatus(cmdErr).String()).
		Inc()
}
