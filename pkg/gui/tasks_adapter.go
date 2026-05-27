package gui

import (
	"context"
	"time"

	"github.com/jesseduffield/lazydocker/pkg/tasks"
)

func (gui *Gui) QueueTask(f func(ctx context.Context)) error {
	return gui.taskManager.NewTask(f)
}

type RenderStringTaskOpts struct {
	Autoscroll    bool
	Wrap          bool
	GetStrContent func() string
}

type TaskOpts struct {
	Autoscroll bool
	Wrap       bool
	Func       func(ctx context.Context)
}

type TickerTaskOpts struct {
	Duration   time.Duration
	Before     func(ctx context.Context)
	Func       func(ctx context.Context, notifyStopped chan struct{})
	Autoscroll bool
	Wrap       bool
}

func (gui *Gui) NewRenderStringTask(opts RenderStringTaskOpts) tasks.TaskFunc {
	return gui.NewMainViewTask(MainViewTaskOpts{
		TaskType:   MainViewTaskTypeOnce,
		Autoscroll: opts.Autoscroll,
		Wrap:       opts.Wrap,
		ClearView:  true,
		RenderFunc: func(ctx context.Context) (string, error) {
			return opts.GetStrContent(), nil
		},
	})
}

func (gui *Gui) NewSimpleRenderStringTask(getContent func() string) tasks.TaskFunc {
	return gui.NewRenderStringMainTask(getContent)
}

func (gui *Gui) NewTask(opts TaskOpts) tasks.TaskFunc {
	return gui.NewMainViewTask(MainViewTaskOpts{
		TaskType:   MainViewTaskTypeStream,
		Autoscroll: opts.Autoscroll,
		Wrap:       opts.Wrap,
		ClearView:  false,
		StreamConfig: &MainViewStreamConfig{
			StreamFunc: func(ctx context.Context, notifyStopped chan struct{}) error {
				opts.Func(ctx)
				return nil
			},
		},
	})
}

func (gui *Gui) NewTickerTask(opts TickerTaskOpts) tasks.TaskFunc {
	return gui.NewMainViewTask(MainViewTaskOpts{
		TaskType:   MainViewTaskTypeTicker,
		Autoscroll: opts.Autoscroll,
		Wrap:       opts.Wrap,
		ClearView:  opts.Before != nil,
		Before:     opts.Before,
		TickerConfig: &MainViewTickerConfig{
			Duration: opts.Duration,
			RenderFunc: func(ctx context.Context, notifyStopped chan struct{}) (string, error) {
				opts.Func(ctx, notifyStopped)
				return "", nil
			},
		},
	})
}
