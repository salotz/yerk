package project

import (
	"context"

	"github.com/salotz/yerk/internal/config"
	"github.com/salotz/yerk/internal/hooks"
)

func (r Resolver) runLifecycleHooks(ctx context.Context, event string, p config.Project, replica, path, from, to string) error {
	uri := "yerk://" + p.Domain + "/" + p.Name
	if replica != "" {
		uri += "/" + replica
	}
	return hooks.Run(ctx, r.Cfg, hooks.Request{
		Event:   event,
		Domain:  p.Domain,
		Project: p.Name,
		Replica: replica,
		Path:    path,
		URI:     uri,
		From:    from,
		To:      to,
	})
}
