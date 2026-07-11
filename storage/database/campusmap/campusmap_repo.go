package campusmap

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

type PlaceFilter struct {
	CampusID, CategoryID int
	Keyword, Status      string
	Page, Size           int
	MinLat, MaxLat       float64
	MinLng, MaxLng       float64
}

type Repo struct{ db *gorm.DB }

var Default Repo

func SetDB(db *gorm.DB)         { Default = Repo{db: db} }
func NewRepo(db *gorm.DB) *Repo { return &Repo{db: db} }

func (r *Repo) ListCampuses(ctx context.Context, publishedOnly bool) ([]Campus, error) {
	var rows []Campus
	q := r.db.WithContext(ctx).Order("sort_order asc, id asc")
	if publishedOnly {
		q = q.Where("status = ?", StatusPublished)
	}
	return rows, q.Find(&rows).Error
}

func (r *Repo) GetCampus(ctx context.Context, id int, publishedOnly bool) (*Campus, error) {
	var row Campus
	q := r.db.WithContext(ctx).Where("id = ?", id)
	if publishedOnly {
		q = q.Where("status = ?", StatusPublished)
	}
	if err := q.First(&row).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *Repo) SaveCampus(ctx context.Context, row *Campus) error {
	return r.db.WithContext(ctx).Save(row).Error
}
func (r *Repo) DeleteCampus(ctx context.Context, id int) error {
	return r.db.WithContext(ctx).Delete(&Campus{}, id).Error
}

func (r *Repo) ListCategories(ctx context.Context, publishedOnly bool) ([]Category, error) {
	var rows []Category
	q := r.db.WithContext(ctx).Order("sort_order asc, id asc")
	if publishedOnly {
		q = q.Where("status = ?", StatusPublished)
	}
	return rows, q.Find(&rows).Error
}

func (r *Repo) GetCategory(ctx context.Context, id int) (*Category, error) {
	var row Category
	if err := r.db.WithContext(ctx).First(&row, id).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *Repo) SaveCategory(ctx context.Context, row *Category) error {
	return r.db.WithContext(ctx).Save(row).Error
}
func (r *Repo) DeleteCategory(ctx context.Context, id int) error {
	return r.db.WithContext(ctx).Delete(&Category{}, id).Error
}

func (r *Repo) placeQuery(ctx context.Context, f PlaceFilter) *gorm.DB {
	q := r.db.WithContext(ctx).Model(&Place{})
	if f.CampusID > 0 {
		q = q.Where("campus_id = ?", f.CampusID)
	}
	if f.CategoryID > 0 {
		q = q.Where("category_id = ?", f.CategoryID)
	}
	if f.Status != "" {
		q = q.Where("status = ?", f.Status)
	}
	if keyword := strings.TrimSpace(f.Keyword); keyword != "" {
		pattern := "%" + strings.ToLower(keyword) + "%"
		q = q.Where("LOWER(name) LIKE ? OR LOWER(CAST(aliases AS TEXT)) LIKE ? OR LOWER(description) LIKE ?", pattern, pattern, pattern)
	}
	if f.MinLat != 0 || f.MaxLat != 0 || f.MinLng != 0 || f.MaxLng != 0 {
		q = q.Where("latitude BETWEEN ? AND ? AND longitude BETWEEN ? AND ?", f.MinLat, f.MaxLat, f.MinLng, f.MaxLng)
	}
	return q
}

func (r *Repo) ListPlaces(ctx context.Context, f PlaceFilter) (int64, []Place, error) {
	if f.Page < 1 {
		f.Page = 1
	}
	if f.Size < 1 {
		f.Size = 20
	}
	if f.Size > 500 {
		f.Size = 500
	}
	q := r.placeQuery(ctx, f)
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return 0, nil, err
	}
	var rows []Place
	err := q.Preload("Category").Preload("Entrances", func(tx *gorm.DB) *gorm.DB { return tx.Order("sort_order asc, id asc") }).
		Preload("Images", func(tx *gorm.DB) *gorm.DB { return tx.Order("sort_order asc, id asc") }).
		Order("sort_order asc, id asc").Offset((f.Page - 1) * f.Size).Limit(f.Size).Find(&rows).Error
	return total, rows, err
}

func (r *Repo) GetPlace(ctx context.Context, id int, publishedOnly bool) (*Place, error) {
	var row Place
	q := r.db.WithContext(ctx).Preload("Campus").Preload("Category").
		Preload("Entrances", func(tx *gorm.DB) *gorm.DB { return tx.Order("sort_order asc, id asc") }).
		Preload("Images", func(tx *gorm.DB) *gorm.DB { return tx.Order("sort_order asc, id asc") }).Where("id = ?", id)
	if publishedOnly {
		q = q.Where("status = ?", StatusPublished)
	}
	if err := q.First(&row).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *Repo) SavePlace(ctx context.Context, row *Place) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		entrances, images := row.Entrances, row.Images
		row.Entrances, row.Images = nil, nil
		if err := tx.Save(row).Error; err != nil {
			return err
		}
		if err := tx.Where("place_id = ?", row.ID).Delete(&Entrance{}).Error; err != nil {
			return err
		}
		if err := tx.Where("place_id = ?", row.ID).Delete(&PlaceImage{}).Error; err != nil {
			return err
		}
		for i := range entrances {
			entrances[i].ID = 0
			entrances[i].PlaceID = row.ID
		}
		for i := range images {
			images[i].ID = 0
			images[i].PlaceID = row.ID
		}
		if len(entrances) > 0 {
			if err := tx.Create(&entrances).Error; err != nil {
				return err
			}
		}
		if len(images) > 0 {
			if err := tx.Create(&images).Error; err != nil {
				return err
			}
		}
		row.Entrances, row.Images = entrances, images
		return nil
	})
}

func (r *Repo) BatchCreatePlaces(ctx context.Context, rows []Place) error {
	if len(rows) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).CreateInBatches(rows, 100).Error
}

func (r *Repo) DeletePlace(ctx context.Context, id int) error {
	return r.db.WithContext(ctx).Delete(&Place{}, id).Error
}
func (r *Repo) IncrementViews(ctx context.Context, id int) error {
	result := r.db.WithContext(ctx).Model(&Place{}).Where("id = ? AND status = ?", id, StatusPublished).
		UpdateColumn("view_count", gorm.Expr("view_count + 1"))
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *Repo) Trending(ctx context.Context, campusID, limit int) ([]Place, error) {
	if limit < 1 || limit > 20 {
		limit = 8
	}
	var rows []Place
	q := r.db.WithContext(ctx).Where("status = ?", StatusPublished)
	if campusID > 0 {
		q = q.Where("campus_id = ?", campusID)
	}
	err := q.Preload("Category").Preload("Images", func(tx *gorm.DB) *gorm.DB { return tx.Order("sort_order asc, id asc").Limit(1) }).
		Order("view_count desc, sort_order asc, id asc").Limit(limit).Find(&rows).Error
	return rows, err
}

func (r *Repo) SaveGraph(ctx context.Context, row *GraphVersion) error {
	return r.db.WithContext(ctx).Save(row).Error
}
func (r *Repo) ListGraphs(ctx context.Context, campusID int) ([]GraphVersion, error) {
	var rows []GraphVersion
	q := r.db.WithContext(ctx)
	if campusID > 0 {
		q = q.Where("campus_id = ?", campusID)
	}
	return rows, q.Order("id desc").Find(&rows).Error
}
func (r *Repo) GetGraph(ctx context.Context, id int) (*GraphVersion, error) {
	var row GraphVersion
	if err := r.db.WithContext(ctx).First(&row, id).Error; err != nil {
		return nil, err
	}
	return &row, nil
}
func (r *Repo) DeleteGraph(ctx context.Context, id int) error {
	return r.db.WithContext(ctx).Delete(&GraphVersion{}, id).Error
}
func (r *Repo) PublishedGraph(ctx context.Context, campusID int) (*GraphVersion, []RouteNode, []RouteEdge, error) {
	var graph GraphVersion
	if err := r.db.WithContext(ctx).Where("campus_id = ? AND status = ?", campusID, StatusPublished).Order("published_at desc, id desc").First(&graph).Error; err != nil {
		return nil, nil, nil, err
	}
	var nodes []RouteNode
	var edges []RouteEdge
	if err := r.db.WithContext(ctx).Where("graph_id = ? AND enabled = ?", graph.ID, true).Find(&nodes).Error; err != nil {
		return nil, nil, nil, err
	}
	if err := r.db.WithContext(ctx).Where("graph_id = ? AND enabled = ?", graph.ID, true).Find(&edges).Error; err != nil {
		return nil, nil, nil, err
	}
	return &graph, nodes, edges, nil
}
func (r *Repo) ListNodes(ctx context.Context, graphID int) ([]RouteNode, error) {
	var rows []RouteNode
	return rows, r.db.WithContext(ctx).Where("graph_id = ?", graphID).Order("id").Find(&rows).Error
}
func (r *Repo) SaveNode(ctx context.Context, row *RouteNode) error {
	return r.db.WithContext(ctx).Save(row).Error
}
func (r *Repo) DeleteNode(ctx context.Context, id int) error {
	return r.db.WithContext(ctx).Delete(&RouteNode{}, id).Error
}
func (r *Repo) ListEdges(ctx context.Context, graphID int) ([]RouteEdge, error) {
	var rows []RouteEdge
	return rows, r.db.WithContext(ctx).Where("graph_id = ?", graphID).Order("id").Find(&rows).Error
}
func (r *Repo) SaveEdge(ctx context.Context, row *RouteEdge) error {
	return r.db.WithContext(ctx).Save(row).Error
}
func (r *Repo) DeleteEdge(ctx context.Context, id int) error {
	return r.db.WithContext(ctx).Delete(&RouteEdge{}, id).Error
}
func (r *Repo) PublishGraph(ctx context.Context, id int) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var graph GraphVersion
		if err := tx.First(&graph, id).Error; err != nil {
			return err
		}
		if err := tx.Model(&GraphVersion{}).Where("campus_id = ? AND status = ?", graph.CampusID, StatusPublished).Updates(map[string]any{"status": StatusDraft, "published_at": nil}).Error; err != nil {
			return err
		}
		now := time.Now()
		return tx.Model(&graph).Updates(map[string]any{"status": StatusPublished, "published_at": &now}).Error
	})
}

func (r *Repo) ListBenchmarks(ctx context.Context, campusID int) ([]RouteBenchmark, error) {
	var rows []RouteBenchmark
	q := r.db.WithContext(ctx)
	if campusID > 0 {
		q = q.Where("campus_id = ?", campusID)
	}
	return rows, q.Order("id asc").Find(&rows).Error
}
func (r *Repo) GetBenchmark(ctx context.Context, id int) (*RouteBenchmark, error) {
	var row RouteBenchmark
	if err := r.db.WithContext(ctx).First(&row, id).Error; err != nil {
		return nil, err
	}
	return &row, nil
}
func (r *Repo) SaveBenchmark(ctx context.Context, row *RouteBenchmark) error {
	return r.db.WithContext(ctx).Save(row).Error
}
func (r *Repo) DeleteBenchmark(ctx context.Context, id int) error {
	return r.db.WithContext(ctx).Delete(&RouteBenchmark{}, id).Error
}

func ValidateGraph(nodes []RouteNode, edges []RouteEdge) []string {
	issues := make([]string, 0)
	nodeSet := map[int]bool{}
	degree := map[int]int{}
	for _, n := range nodes {
		if n.Enabled {
			nodeSet[n.ID] = true
		}
	}
	seen := map[string]bool{}
	adjacency := map[int][]int{}
	for _, e := range edges {
		if !e.Enabled {
			continue
		}
		if !nodeSet[e.FromNodeID] || !nodeSet[e.ToNodeID] {
			issues = append(issues, fmt.Sprintf("边 %d 引用了不存在或停用的节点", e.ID))
		}
		if e.FromNodeID == e.ToNodeID {
			issues = append(issues, fmt.Sprintf("边 %d 起终点相同", e.ID))
		}
		if len(e.Geometry) < 2 {
			issues = append(issues, fmt.Sprintf("边 %d 缺少完整折线", e.ID))
		}
		key := fmt.Sprintf("%d:%d", e.FromNodeID, e.ToNodeID)
		if e.Bidirectional && e.FromNodeID > e.ToNodeID {
			key = fmt.Sprintf("%d:%d", e.ToNodeID, e.FromNodeID)
		}
		if seen[key] {
			issues = append(issues, fmt.Sprintf("边 %d 与已有边重复", e.ID))
		}
		seen[key] = true
		degree[e.FromNodeID]++
		degree[e.ToNodeID]++
		if nodeSet[e.FromNodeID] && nodeSet[e.ToNodeID] {
			adjacency[e.FromNodeID] = append(adjacency[e.FromNodeID], e.ToNodeID)
			adjacency[e.ToNodeID] = append(adjacency[e.ToNodeID], e.FromNodeID)
		}
	}
	for id := range nodeSet {
		if degree[id] == 0 {
			issues = append(issues, fmt.Sprintf("节点 %d 为孤立节点", id))
		}
	}
	if len(nodeSet) > 0 {
		var start int
		for id := range nodeSet {
			start = id
			break
		}
		visited := map[int]bool{start: true}
		queue := []int{start}
		for len(queue) > 0 {
			current := queue[0]
			queue = queue[1:]
			for _, next := range adjacency[current] {
				if !visited[next] {
					visited[next] = true
					queue = append(queue, next)
				}
			}
		}
		if len(visited) != len(nodeSet) {
			issues = append(issues, fmt.Sprintf("路网存在断开的连通分量：%d 个节点不可从主路网到达", len(nodeSet)-len(visited)))
		}
	}
	return issues
}

func IsNotFound(err error) bool { return errors.Is(err, gorm.ErrRecordNotFound) }
