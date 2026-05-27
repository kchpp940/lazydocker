package gui

import (
	"context"
	"time"

	"github.com/jesseduffield/lazydocker/pkg/tasks"
)

type MainViewTaskType int

const (
	MainViewTaskTypeOnce MainViewTaskType = iota
	MainViewTaskTypeTicker
	MainViewTaskTypeStream
)

type MainViewTaskOpts struct {
	TaskType     MainViewTaskType
	Autoscroll   bool
	Wrap         bool
	ClearView    bool
	Before       func(ctx context.Context)
	RenderFunc   func(ctx context.Context) (string, error)
	TickerConfig *MainViewTickerConfig
	StreamConfig *MainViewStreamConfig
}

type MainViewTickerConfig struct {
	Duration   time.Duration
	RenderFunc func(ctx context.Context, notifyStopped chan struct{}) (string, error)
}

type MainViewStreamConfig struct {
	StreamFunc func(ctx context.Context, notifyStopped chan struct{}) error
}

func (gui *Gui) NewMainViewTask(opts MainViewTaskOpts) tasks.TaskFunc {
	return func(ctx context.Context) {
		mainView := gui.Views.Main
		mainView.Autoscroll = opts.Autoscroll
		mainView.Wrap = opts.Wrap

		if opts.ClearView {
			gui.clearMainView()
		}

		if opts.Before != nil {
			opts.Before(ctx)
		}

		switch opts.TaskType {
		case MainViewTaskTypeOnce:
			gui.executeOnceTask(ctx, opts)
		case MainViewTaskTypeTicker:
			gui.executeTickerTask(ctx, opts)
		case MainViewTaskTypeStream:
			gui.executeStreamTask(ctx, opts)
		}
	}
}

func (gui *Gui) executeOnceTask(ctx context.Context, opts MainViewTaskOpts) {
	if opts.RenderFunc == nil {
		return
	}

	content, err := opts.RenderFunc(ctx)
	if err != nil {
		gui.handleMainViewTaskError(err)
		return
	}

	gui.RenderStringMain(content)
}

func (gui *Gui) executeTickerTask(ctx context.Context, opts MainViewTaskOpts) {
	if opts.TickerConfig == nil || opts.TickerConfig.RenderFunc == nil {
		return
	}

	notifyStopped := make(chan struct{}, 10)
	tickChan := time.NewTicker(opts.TickerConfig.Duration)
	defer tickChan.Stop()

	gui.renderTickerTick(ctx, opts, notifyStopped)

	for {
		select {
		case <-notifyStopped:
			gui.Log.Info("exiting main view ticker task due to notifyStopped channel")
			return
		case <-ctx.Done():
			gui.Log.Info("exiting main view ticker task due to context cancellation")
			return
		case <-tickChan.C:
			gui.Log.Info("running main view ticker task again")
			gui.renderTickerTick(ctx, opts, notifyStopped)
		}
	}
}

func (gui *Gui) renderTickerTick(ctx context.Context, opts MainViewTaskOpts, notifyStopped chan struct{}) {
	content, err := opts.TickerConfig.RenderFunc(ctx, notifyStopped)
	if err != nil {
		gui.handleMainViewTaskError(err)
		return
	}
	if content != "" {
		gui.reRenderStringMain(content)
	}
}

func (gui *Gui) handleMainViewTaskError(err error) {
	gui.Log.Error(err)
	gui.RenderStringMain("Error: " + err.Error())
}

func (gui *Gui) executeStreamTask(ctx context.Context, opts MainViewTaskOpts) {
	if opts.StreamConfig == nil || opts.StreamConfig.StreamFunc == nil {
		return
	}

	notifyStopped := make(chan struct{}, 10)
	defer func() {
		notifyStopped <- struct{}{}
	}()

	if err := opts.StreamConfig.StreamFunc(ctx, notifyStopped); err != nil {
		gui.handleMainViewTaskError(err)
	}
}

func (gui *Gui) NewRenderStringMainTask(getContent func() string) tasks.TaskFunc {
	return gui.NewMainViewTask(MainViewTaskOpts{
		TaskType:   MainViewTaskTypeOnce,
		Autoscroll: false,
		Wrap:       gui.Config.UserConfig.Gui.WrapMainPanel,
		ClearView:  true,
		RenderFunc: func(ctx context.Context) (string, error) {
			return getContent(), nil
		},
	})
}
