package accounts

import (
	"context"
	"crypto/rsa"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/hasura/go-graphql-client"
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

func NewServiceCaller(s Settings) (*ServiceCaller, error) {
	// Following a redirect would resend the client assertion or the bearer
	// token to wherever the response points.
	noRedirect := func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }

	src, err := servicetoken.New(servicetoken.Config{
		TokenURL:   s.TokenURL,
		ClientID:   s.ClientID,
		Audience:   s.Audience,
		Key:        s.Key,
		HTTPClient: &http.Client{Timeout: tokenFetchTimeout, CheckRedirect: noRedirect},
	})
	if err != nil {
		return nil, fmt.Errorf("accounts service caller: %w", err)
	}

	httpClient := &http.Client{
		Transport: &servicetoken.Transport{
			Source: src,
			Base:   gqlclient.NewAccountsTransport(http.DefaultTransport, gqlclient.InternalServiceVisualizerAPI),
		},
		Timeout:       time.Duration(s.Timeout) * time.Second,
		CheckRedirect: noRedirect,
	}
	gql := graphql.NewClient(strings.TrimRight(s.Host, "/")+"/api/graphql", httpClient)

	return &ServiceCaller{
		users:      gqluser.NewRepo(gql),
		workspaces: gqlworkspace.NewRepo(gql),
	}, nil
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
