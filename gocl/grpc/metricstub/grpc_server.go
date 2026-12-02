package metricstub

import (
	"rn.m.vo7.io/vo7io/m/gocl/diag/attrname"
	"rn.m.vo7.io/vo7io/m/gocl/diag/prometric"
)

var (
	GRPCServerClientAppHandledTotal = prometric.MustNewCounterVec(
		false,
		prometric.CLMetricsSubsystemName("grpc_server"),
		"client_app_handled_total",
		"indicates the count of handled gRPC requests",
		[]string{
			string(attrname.RPCService),
			string(attrname.RPCMethod),
			string(attrname.RPCType),
			string(attrname.StatusCode),
			string(attrname.UserAgent),
			string(attrname.UserAgentAppCmd),
			string(attrname.UserIdentityProvider),
			string(attrname.UserRole),
		})

	GRPCServerClientAppHandledSeconds = prometric.MustNewHistogramVec(
		false,
		prometric.CLMetricsSubsystemName("grpc_server"),
		"client_app_handled_seconds",
		"indicates the count/duration of handled gRPC requests",
		[]string{
			string(attrname.RPCService),
			string(attrname.RPCMethod),
			string(attrname.RPCType),
			string(attrname.StatusCode),
			string(attrname.UserAgent),
			string(attrname.UserAgentAppCmd),
			string(attrname.UserIdentityProvider),
			string(attrname.UserRole),
		})
)
