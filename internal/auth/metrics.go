package auth

import "github.com/prometheus/client_golang/prometheus"

var authLoginAttemptsTotal = prometheus.NewCounterVec(
	prometheus.CounterOpts{
		Name: "auth_login_attempts_total",
		Help: "Total number of login attempts",
	},
	[]string{"result"},
)

var authLoginFailuresTotal = prometheus.NewCounterVec(
	prometheus.CounterOpts{
		Name: "auth_login_failures_total",
		Help: "Total number of login failures by reason",
	},
	[]string{"reason"},
)

func init() {
	prometheus.MustRegister(authLoginAttemptsTotal, authLoginFailuresTotal)
}
