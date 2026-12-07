package accounts

import (
	"context"
	"crypto/rsa"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/reearth/reearth-accounts/server/pkg/gqlclient"
	gqluser "github.com/reearth/reearth-accounts/server/pkg/gqlclient/user"
	gqlworkspace "github.com/reearth/reearth-accounts/server/pkg/gqlclient/workspace"
	accountsID "github.com/reearth/reearth-accounts/server/pkg/id"
	"github.com/reearth/reearth-accounts/server/pkg/servicetoken"
	accountsUser "github.com/reearth/reearth-accounts/server/pkg/user"
	accountsWorkspace "github.com/reearth/reearth-accounts/server/pkg/workspace"
)

const tokenFetchTimeout = 10 * time.Second

type Settings struct {
	Host     string
	Timeout  int
	TokenURL string
	ClientID string
	Audience string
	Key      *rsa.PrivateKey
}

type Identity struct {
	User       *accountsUser.User
	Workspaces accountsWorkspace.List
}

type ServiceCaller struct {
	users      gqluser.Repo
	workspaces gqlworkspace.WorkspaceRepo
}

// Following a redirect would resend the client assertion or the bearer token
// to wherever the response points.
var errRedirect = errors.New("accounts service caller: refusing to follow a redirect")

type noRedirect struct{ next http.RoundTripper }

func (t noRedirect) RoundTrip(req *http.Request) (*http.Response, error) {
	res, err := t.next.RoundTrip(req)
	if err != nil {
		return nil, err
	}
	if res.StatusCode >= 300 && res.StatusCode < 400 {
		_ = res.Body.Close()
		return nil, errRedirect
	}
	return res, nil
}

func NewServiceCaller(s Settings) (*ServiceCaller, error) {
	src, err := servicetoken.New(servicetoken.Config{
		TokenURL: s.TokenURL,
		ClientID: s.ClientID,
		Audience: s.Audience,
		Key:      s.Key,
		HTTPClient: &http.Client{
			Timeout:       tokenFetchTimeout,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	})
	if err != nil {
		return nil, fmt.Errorf("accounts service caller: %w", err)
	}

	c := gqlclient.NewClient(s.Host, s.Timeout, &servicetoken.Transport{
		Source: src,
		Base:   gqlclient.NewAccountsTransport(noRedirect{next: http.DefaultTransport}, gqlclient.InternalServiceVisualizerAPI),
	})
	return &ServiceCaller{users: c.UserRepo, workspaces: c.WorkspaceRepo}, nil
}

func (s *ServiceCaller) Resolve(ctx context.Context, uid accountsID.UserID) (*Identity, error) {
	ctx = servicetoken.WithActAs(ctx, "user:"+uid.String())

	u, err := s.users.FindMe(ctx)
	if err != nil {
		return nil, fmt.Errorf("accounts service caller: me: %w", err)
	}
	if u == nil || u.ID() != uid {
		return nil, errors.New("accounts service caller: me returned a different user than the act-as subject")
	}

	ws, err := s.workspaces.FindByUser(ctx, uid.String())
	if err != nil {
		return nil, fmt.Errorf("accounts service caller: findByUser: %w", err)
	}

	return &Identity{User: u, Workspaces: ws}, nil
}
