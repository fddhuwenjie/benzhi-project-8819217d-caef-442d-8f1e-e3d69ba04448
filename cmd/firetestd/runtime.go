package main

import (
	"fmt"
	"path/filepath"

	"firetest-evidence-governance/internal/application"
	"firetest-evidence-governance/internal/archive"
	"firetest-evidence-governance/internal/eventstore"
	"firetest-evidence-governance/internal/httpapi"
)

type runtime struct {
	store   *eventstore.Store
	service *application.Service
	server  *httpapi.Server
}

func buildRuntime(c config) (*runtime, error) {
	store, err := eventstore.Open(filepath.Join(c.dataDir, "store"))
	if err != nil {
		return nil, fmt.Errorf("打开事件存储: %w", err)
	}
	archiver, err := archive.New(filepath.Join(c.dataDir, "archives"), store)
	if err != nil {
		store.Close()
		return nil, fmt.Errorf("初始化封存器: %w", err)
	}
	service := application.New(store, archiver)
	api := httpapi.New(service)
	return &runtime{store: store, service: service, server: httpapi.NewServer(c.addr, api.Handler())}, nil
}
func (r *runtime) close() { r.service.Close(); _ = r.store.Close() }
