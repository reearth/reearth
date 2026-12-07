package accounts

import (
	"context"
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
	"github.com/reearth/reearth/server/internal/app/config"
)

const tokenFetchTimeout = 10 * time.Second

// Identity is a user and the workspaces they belong to, as accounts reports them.
type Identity struct {
	User       *accountsUser.User
	Workspaces accountsWorkspace.List
}

// ServiceCaller reads a user's profile and workspaces from accounts as a
// registered service caller acting for that user (ADR-0002 case C). Its client
// never carries a user token, so the client token and the act-as subject are
// never mixed with one.
type ServiceCaller struct {
	users      gqluser.Repo
	workspaces gqlworkspace.WorkspaceRepo
}

// NewServiceCaller returns (nil, nil) when no service caller setting is set.
func NewServiceCaller(c config.AccountsAPIConfig) (*ServiceCaller, error) {
	settings := []struct{ env, value string }{
		{"REEARTH_ACCOUNTSAPI_AUDIENCE", c.Audience},
		{"REEARTH_ACCOUNTSAPI_CLIENTID", c.ClientID},
		{"REEARTH_ACCOUNTSAPI_TOKENURL", c.TokenURL},
		{"REEARTH_ACCOUNTSAPI_CLIENTKEY", c.ClientKey},
	}
	var missing []string
	for _, s := range settings {
		if s.value == "" {
			missing = append(missing, s.env)
		}
	}
	if len(missing) == len(settings) {
		return nil, nil
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("accounts service caller: set all or none of the service caller settings; missing %s", strings.Join(missing, ", "))
	}

	key, err := servicetoken.ParsePrivateKeyPEM([]byte(c.ClientKey))
	if err != nil {
		return nil, fmt.Errorf("accounts service caller: REEARTH_ACCOUNTSAPI_CLIENTKEY: %w", err)
	}

	// Following a redirect would resend the client assertion or the bearer
	// token to wherever the response points.
	noRedirect := func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }

	src, err := servicetoken.New(servicetoken.Config{
		TokenURL:   c.TokenURL,
		ClientID:   c.ClientID,
		Audience:   c.Audience,
		Key:        key,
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
		Timeout:       time.Duration(c.Timeout) * time.Second,
		CheckRedirect: noRedirect,
	}
	gql := graphql.NewClient(strings.TrimRight(c.Host, "/")+"/api/graphql", httpClient)

	return &ServiceCaller{
		users:      gqluser.NewRepo(gql),
		workspaces: gqlworkspace.NewRepo(gql),
	}, nil
}

// Resolve acts for uid and makes only the two calls accounts allows a user
// subject: me, then findByUser.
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
