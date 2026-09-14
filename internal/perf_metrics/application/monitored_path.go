package application

import (
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/dbutil"
	perfdb "github.com/domye/campus/storage/database/perf_metrics"
)

// MonitoredPathItem 受控路径视图
// safe for concurrent calls — 不可变值对象
type MonitoredPathItem struct {
	ID      int    `json:"id"`
	Path    string `json:"path"`
	Enabled bool   `json:"enabled"`
	Visible bool   `json:"visible"`
	Note    string `json:"note,omitempty"`
}

func toItem(p *perfdb.MonitoredPath) MonitoredPathItem {
	return MonitoredPathItem{
		ID:      p.ID,
		Path:    p.Path,
		Enabled: p.Enabled,
		Visible: p.Visible,
		Note:    p.Note,
	}
}

// ListMonitoredPaths 列显所有受控路径
func (s *Service) ListMonitoredPaths() ([]MonitoredPathItem, error) {
	paths, err := s.dbRepo.ListMonitoredPaths()
	if err != nil {
		return nil, err
	}
	items := make([]MonitoredPathItem, len(paths))
	for i, p := range paths {
		items[i] = toItem(&p)
	}
	return items, nil
}

// CreateMonitoredPath 创建受控路径，返回创建的视图
func (s *Service) CreateMonitoredPath(path string, enabled, visible bool, note string) (*MonitoredPathItem, error) {
	mp := &perfdb.MonitoredPath{
		Path:    path,
		Enabled: enabled,
		Visible: visible,
		Note:    note,
	}
	if err := s.dbRepo.CreateMonitoredPath(mp); err != nil {
		return nil, err
	}
	item := toItem(mp)
	return &item, nil
}

// UpdateMonitoredPath 更新受控路径，返回更新后的视图
func (s *Service) UpdateMonitoredPath(id int, path string, enabled, visible *bool, note string) (*MonitoredPathItem, error) {
	existing, err := s.dbRepo.GetMonitoredPath(id)
	if err != nil {
		if dbutil.IsNotFound(err) {
			return nil, apperror.NewAppError(apperror.ErrCodeNotFound, "受控路径不存在")
		}
		return nil, err
	}
	if path != "" {
		existing.Path = path
	}
	if enabled != nil {
		existing.Enabled = *enabled
	}
	if visible != nil {
		existing.Visible = *visible
	}
	existing.Note = note

	if err := s.dbRepo.UpdateMonitoredPath(existing); err != nil {
		return nil, err
	}
	item := toItem(existing)
	return &item, nil
}

// DeleteMonitoredPath 删除受控路径
func (s *Service) DeleteMonitoredPath(id int) error {
	return s.dbRepo.DeleteMonitoredPath(id)
}
