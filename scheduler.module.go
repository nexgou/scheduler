package scheduler

import (
	"github.com/nexgou/server/src/common"
	"github.com/nexgou/server/src/core"
	"github.com/nexgou/server/src/logger"
	"github.com/nexgou/server/src/module/cron"
)

// Module is a ready-to-use Nexgou module that registers and exports SchedulerService.
// It automatically imports CronModule as a dependency.
//
// Usage:
//
//	var AppModule = nexgou.Module(nexgou.ModuleOptions{
//	    Imports: []nexgou.IModule{nexgou.LogModule, scheduler.Module},
//	})
//
//	func NewCleanupService(sched *scheduler.SchedulerService) *CleanupService { ... }
var Module common.IModule = core.NewModule(common.ModuleOptions{
	Imports: []common.IModule{
		logger.LogModule,
		cron.Module,
	},
	Providers: []any{NewSchedulerService},
	Exports:   []any{NewSchedulerService},
})
