package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// UserRegisterTotal 是一个计数器，用于记录用户注册的总数。
var UserRegisterTotal = promauto.NewCounter(
	prometheus.CounterOpts{
		Name: "user_register_total",
		Help: "Total number of user registrations.",
	},
)

// RecordUserRegister 增加用户注册计数。
func RecordUserRegister() {
	UserRegisterTotal.Inc()
}