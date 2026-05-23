# Scheduler Module

Fluent task scheduling API built on top of `CronModule`. Replaces raw cron expressions with readable builder calls.

## When to use

Use `SchedulerModule` when you want a more readable alternative to cron expressions:

```go
// Instead of: cron.AddJob("cleanup", "0 */5 * * * *", fn)
sched.Every(5 * time.Minute).Named("cleanup").Do(fn)
```

Use `SchedulerModule` when you prefer fluent chaining over remembering cron syntax, and use `CronModule` directly when you need full cron expression control.

## Configuration

No environment variables required. `SchedulerModule` depends on `CronModule` (imported automatically).

## API Reference

### `SchedulerService`

| Method | Signature | Description |
|--------|-----------|-------------|
| `Every` | `(d time.Duration) *TaskBuilder` | Run at a fixed interval |
| `Cron` | `(expr string) *TaskBuilder` | Use a raw cron expression |
| `Hourly` | `() *TaskBuilder` | Run once per hour |
| `Daily` | `() *TaskBuilder` | Run daily at midnight |
| `Weekly` | `() *TaskBuilder` | Run weekly (Sunday midnight) |
| `Monthly` | `() *TaskBuilder` | Run monthly (1st of the month) |
| `Remove` | `(name string)` | Cancel a named task |
| `Start` | `()` | Start the scheduler |
| `Stop` | `()` | Stop the scheduler gracefully |

### `TaskBuilder`

```go
builder.Named("task-name").Do(func() { ... })
```

`Named` sets a unique name; `Do` registers and schedules the function.

## Practical Usage

### 1. Interval-based tasks

```go
func NewCleanupService(sched *nexgou.SchedulerService) *CleanupService {
    svc := &CleanupService{sched: sched}

    sched.Every(5 * time.Minute).Named("cache-purge").Do(svc.PurgeCache)
    sched.Every(24 * time.Hour).Named("log-rotate").Do(svc.RotateLogs)

    sched.Start()
    return svc
}
```

### 2. Cron expressions for business hours

```go
// Monday–Friday at 9:00 AM
sched.Cron("0 0 9 * * 1-5").Named("morning-briefing").Do(s.SendBriefing)

// Every day at 23:59
sched.Cron("0 59 23 * * *").Named("midnight-backup").Do(s.BackupDatabase)
```

### 3. Calendar shortcuts

```go
sched.Daily().Named("daily-digest").Do(s.SendDailyDigest)
sched.Weekly().Named("weekly-report").Do(s.GenerateWeeklyReport)
sched.Monthly().Named("invoice-run").Do(s.GenerateInvoices)
```

### 4. Remove a task at runtime

```go
func (s *CleanupService) SuspendCachePurge() {
    s.sched.Remove("cache-purge")
}
```

### 5. Module wiring

```go
var AppModule = nexgou.Module(nexgou.ModuleOptions{
    Imports:   []nexgou.IModule{nexgou.LogModule, nexgou.SchedulerModule},
    Providers: []any{NewCleanupService},
})
```

> `SchedulerModule` already imports `CronModule` internally — you do not need to add it separately.

---

# Módulo Scheduler

API fluente sobre `CronService`. Define tareas con una sintaxis legible y encadenada.

## Cuándo usarlo

Usa `SchedulerModule` cuando prefieras:

- Una API legible en lugar de expresiones cron crudas
- Encadenamiento de opciones: nombre, zona horaria, habilitación condicional
- Mismas garantías que `CronModule` pero con código más expresivo

## Configuración

No requiere variables de entorno. Importa `CronModule` automáticamente.

## Referencia de API

### `SchedulerService`

Devuelve un `*JobBuilder` que se configura mediante encadenamiento:

| Método | Descripción |
|--------|-------------|
| `Every(d time.Duration)` | Repetir cada duración |
| `Cron(spec string)` | Expresión cron de 6 campos |
| `Daily()` | Atajo para `@daily` |
| `Weekly()` | Atajo para `@weekly` |
| `Monthly()` | Atajo para `@monthly` |
| `Hourly()` | Atajo para `@hourly` |

### `JobBuilder`

| Método | Descripción |
|--------|-------------|
| `.Named(name string)` | Asignar un nombre descriptivo al trabajo |
| `.Do(fn func())` | Registrar la función y añadir el trabajo al scheduler |
| `.If(condition bool)` | Registrar solo si la condición es verdadera |

## Uso práctico

### 1. Tarea cada 5 minutos

```go
func NewSyncService(s *nexgou.SchedulerService) *SyncService {
    s.Every(5 * time.Minute).Named("sync-external").Do(func() {
        syncExternalData()
    })
    return &SyncService{scheduler: s}
}
```

### 2. Tarea diaria a las 9 AM

```go
s.Cron("0 0 9 * * *").Named("morning-report").Do(func() {
    generateDailyReport()
})
```

### 3. Usando atajos

```go
s.Daily().Named("cleanup").Do(cleanupTempFiles)
s.Weekly().Named("weekly-digest").Do(sendWeeklyDigest)
s.Hourly().Named("health-check").Do(checkHealth)
```

### 4. Habilitación condicional

```go
// Solo activar en producción
s.Every(time.Minute).
    Named("metrics-push").
    If(os.Getenv("APP_ENV") == "production").
    Do(pushMetrics)
```

### 5. Configuración de módulo

```go
var AppModule = nexgou.Module(nexgou.ModuleOptions{
    Imports: []nexgou.IModule{
        nexgou.LogModule,
        nexgou.SchedulerModule, // incluye CronModule automáticamente
    },
    Providers: []any{NewSyncService},
})
```
