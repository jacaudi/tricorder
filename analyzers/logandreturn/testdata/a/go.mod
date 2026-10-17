module a

go 1.27

require (
	github.com/rs/zerolog v0.0.0
	go.uber.org/zap v0.0.0
	k8s.io/klog/v2 v2.0.0
)

replace (
	github.com/rs/zerolog => ./zerolog
	go.uber.org/zap => ./zap
	k8s.io/klog/v2 => ./klog
)
