module github.com/nexgou/server/src/module/scheduler

go 1.26.3

require (
	github.com/nexgou/server v0.0.0
	github.com/nexgou/server/src/module/cron v0.0.0
)

require github.com/robfig/cron/v3 v3.0.1 // indirect

replace (
	github.com/nexgou/server => ../../server
	github.com/nexgou/server/src/module/cron => ../cron
)
