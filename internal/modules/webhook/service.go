package webhook

import (
	"context"
	"errors"
	"strings"

	"gorm.io/gorm"

	"nexforum--git/core/response"
)

func badReq(msg string) error { return response.BadRequest("error.bad_request").WithMsg(msg) }

func splitEvents(s string) []string {
	out := make([]string, 0, 4)
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func joinEvents(ev []string) string {
	seen := map[string]bool{}
	out := make([]string, 0, len(ev))
	for _, e := range ev {
		e = strings.TrimSpace(e)
		if e == "" || seen[e] {
			continue
		}
		seen[e] = true
		out = append(out, e)
	}
	return strings.Join(out, ",")
}

type Service struct{ db *gorm.DB }

func NewService(db *gorm.DB) *Service { return &Service{db: db} }

func toEndpointView(ep *Endpoint) EndpointView {
	return EndpointView{
		ID: ep.ID.String(), Name: ep.Name, URL: ep.URL,
		Events: splitEvents(ep.Events), Enabled: ep.Enabled,
		CreatedAt: ep.CreatedAt, UpdatedAt: ep.UpdatedAt,
	}
}

func (s *Service) List(ctx context.Context) ([]EndpointView, error) {
	var rows []Endpoint
	if err := s.db.WithContext(ctx).Order("id DESC").Limit(100).Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]EndpointView, len(rows))
	for i := range rows {
		out[i] = toEndpointView(&rows[i])
	}
	return out, nil
}

func (s *Service) get(ctx context.Context, id int64) (*Endpoint, error) {
	var ep Endpoint
	err := s.db.WithContext(ctx).Where("id = ?", id).Take(&ep).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, response.NotFound("error.not_found")
	}
	if err != nil {
		return nil, err
	}
	return &ep, nil
}

func (s *Service) Create(ctx context.Context, f CreateForm) (*EndpointView, error) {
	if err := validateURL(f.URL); err != nil {
		return nil, err
	}
	if err := validateEvents(f.Events); err != nil {
		return nil, err
	}
	enabled := true
	if f.Enabled != nil {
		enabled = *f.Enabled
	}
	ep := &Endpoint{
		Name: strings.TrimSpace(f.Name), URL: strings.TrimSpace(f.URL),
		Secret: f.Secret, Events: joinEvents(f.Events), Enabled: enabled,
	}
	if err := s.db.WithContext(ctx).Create(ep).Error; err != nil {
		return nil, err
	}
	v := toEndpointView(ep)
	return &v, nil
}

func (s *Service) Update(ctx context.Context, id int64, f UpdateForm) (*EndpointView, error) {
	ep, err := s.get(ctx, id)
	if err != nil {
		return nil, err
	}
	if f.URL != nil {
		if err := validateURL(*f.URL); err != nil {
			return nil, err
		}
		ep.URL = strings.TrimSpace(*f.URL)
	}
	if f.Events != nil {
		if err := validateEvents(*f.Events); err != nil {
			return nil, err
		}
		ep.Events = joinEvents(*f.Events)
	}
	if f.Name != nil {
		ep.Name = strings.TrimSpace(*f.Name)
	}
	if f.Secret != nil {
		if len(*f.Secret) < 16 {
			return nil, badReq("secret 至少 16 位")
		}
		ep.Secret = *f.Secret
	}
	if f.Enabled != nil {
		ep.Enabled = *f.Enabled
	}
	if err := s.db.WithContext(ctx).Save(ep).Error; err != nil {
		return nil, err
	}
	v := toEndpointView(ep)
	return &v, nil
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if _, err := s.get(ctx, id); err != nil {
		return err
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("endpoint_id = ?", id).Delete(&Delivery{}).Error; err != nil {
			return err
		}
		return tx.Where("id = ?", id).Delete(&Endpoint{}).Error
	})
}

func (s *Service) Deliveries(ctx context.Context, endpointID int64) ([]DeliveryView, error) {
	if _, err := s.get(ctx, endpointID); err != nil {
		return nil, err
	}
	var rows []Delivery
	if err := s.db.WithContext(ctx).Where("endpoint_id = ?", endpointID).
		Order("id DESC").Limit(50).Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]DeliveryView, len(rows))
	for i := range rows {
		out[i] = DeliveryView{
			ID: rows[i].ID.String(), EndpointID: rows[i].EndpointID.String(),
			Event: rows[i].Event, Status: rows[i].Status, Attempts: rows[i].Attempts,
			LastError: rows[i].LastError, CreatedAt: rows[i].CreatedAt,
		}
	}
	return out, nil
}
