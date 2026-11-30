package http

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"knova/backend/infra/logging"
	"knova/backend/modules/workspace/api"
)

type fakeWorkspaces struct {
	w          api.Workspace
	create     api.CreateInput
	list       api.ListInput
	patch      api.UpdateProfileInput
	trace      logging.TraceContext
	err        error
	panicOnGet bool
	nameCalls  int
}

func (f *fakeWorkspaces) Create(ctx context.Context, input api.CreateInput) (api.Workspace, error) {
	f.nameCalls++
	f.create, f.trace = input, logging.TraceFromContext(ctx)
	return f.w, f.err
}

func (f *fakeWorkspaces) Get(_ context.Context, _ string) (api.Workspace, error) {
	if f.panicOnGet {
		panic("test panic")
	}
	return f.w, f.err
}

func (f *fakeWorkspaces) List(_ context.Context, input api.ListInput) ([]api.Workspace, error) {
	f.list = input
	return nil, f.err
}

func (f *fakeWorkspaces) Rename(_ context.Context, id, name string) (api.Workspace, error) {
	f.nameCalls++
	w := f.w
	w.WorkspaceID, w.Name = id, name
	return w, f.err
}

func (f *fakeWorkspaces) UpdateProfile(_ context.Context, _ string, input api.UpdateProfileInput) (api.Workspace, error) {
	f.patch = input
	return f.w, f.err
}

func (f *fakeWorkspaces) Archive(_ context.Context, _ string) (api.Workspace, error) {
	w := f.w
	w.Status = api.StatusArchived
	return w, f.err
}

func (f *fakeWorkspaces) Restore(_ context.Context, _ string) (api.Workspace, error) {
	w := f.w
	w.Status = api.StatusActive
	return w, f.err
}

func TestWorkspaceRoutes(t *testing.T) {
	const base = "/api/v1/workspaces"
	fake := &fakeWorkspaces{w: api.Workspace{WorkspaceID: "ws_test", Name: "Test", Status: api.StatusActive}}
	router := NewRouter(fake, slog.New(slog.NewTextHandler(io.Discard, nil)))

	request := func(method, path, body string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("X-Request-ID", "test-request")
		req.Header.Set("Traceparent", "00-0123456789abcdef0123456789abcdef-0123456789abcdef-01")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}
	tests := []struct {
		name, method, path, body string
		status                   int
		err                      error
		want                     string
	}{
		{"health", http.MethodGet, "/healthz", "", 200, nil, `"status":"ok"`},
		{"create", http.MethodPost, base, `{"name":"Test"}`, 201, nil, `"workspace_id":"ws_test"`},
		{"list", http.MethodGet, base+"?status=active&limit=3&offset=2", "", 200, nil, "[]"},
		{"get", http.MethodGet, base+"/ws_test", "", 200, nil, `"profile":{`},
		{"rename", http.MethodPatch, base+"/ws_test", `{"name":"Renamed"}`, 200, nil, `"name":"Renamed"`},
		{"patch", http.MethodPatch, base+"/ws_test/profile", `{"scope":""}`, 200, nil, `"scope":""`},
		{"archive", http.MethodPost, base+"/ws_test/archive", "", 200, nil, `"status":"archived"`},
		{"restore", http.MethodPost, base+"/ws_test/restore", "", 200, nil, `"status":"active"`},
		{"bad name", http.MethodPost, base, `{"name":"Test"}`, 400, api.ErrInvalidName, `"error"`},
		{"bad list", http.MethodGet, base+"?limit=-1", "", 400, nil, `"error"`},
		{"malformed patch", http.MethodPatch, base+"/ws_test/profile", `{"scope":1}`, 400, nil, `"error"`},
		{"trailing document", http.MethodPatch, base+"/ws_test/profile", `{}{}`, 400, nil, `"error"`},
		{"missing", http.MethodGet, base+"/ws_test", "", 404, api.ErrNotFound, `"error"`},
		{"archived", http.MethodPatch, base+"/ws_test/profile", `{}`, 409, api.ErrWorkspaceArchived, `"error"`},
		{"unexpected", http.MethodGet, base+"/ws_test", "", 500, errors.New("secret"), "internal server error"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fake.err = tc.err
			resp := request(tc.method, tc.path, tc.body)
			if resp.Code != tc.status || !json.Valid(resp.Body.Bytes()) || !strings.Contains(resp.Body.String(), tc.want) {
				t.Fatalf("got %d %s", resp.Code, resp.Body.String())
			}
			if resp.Header().Get("X-Request-ID") != "test-request" || strings.Contains(resp.Body.String(), "secret") {
				t.Fatalf("unexpected response: %v %s", resp.Header(), resp.Body.String())
			}
			switch tc.name {
			case "create":
				if fake.create.Name != "Test" || fake.trace.RequestID != "test-request" ||
					fake.trace.SpanID != "0123456789abcdef" || fake.trace.TraceID != "0123456789abcdef0123456789abcdef" ||
					resp.Header().Get("Location") != base+"/ws_test" {
					t.Fatalf("create input %+v, trace %+v, headers %v", fake.create, fake.trace, resp.Header())
				}
			case "list":
				if fake.list != (api.ListInput{Status: api.StatusActive, Limit: 3, Offset: 2}) {
					t.Fatalf("list input: %+v", fake.list)
				}
			case "patch":
				if fake.patch.Scope == nil || *fake.patch.Scope != "" || fake.patch.Audience != nil {
					t.Fatalf("patch input: %+v", fake.patch)
				}
			}
		})
	}
	fake.panicOnGet = true
	if resp := request(http.MethodGet, base+"/ws_test", ""); resp.Code != 500 {
		t.Fatalf("panic recovery: %d %s", resp.Code, resp.Body.String())
	}
}

func TestListWorkspacesQuery(t *testing.T) {
	tests := []struct {
		name       string
		query      string
		wantCode   int
		wantFilter api.Status
		wantLimit  int32
	}{
		{"omitted", "", http.StatusOK, api.StatusActive, 20},
		{"empty", "?status=", http.StatusOK, api.StatusActive, 20},
		{"active", "?status=active", http.StatusOK, api.StatusActive, 20},
		{"all", "?status=all", http.StatusOK, "", 20},
		{"archived", "?status=archived", http.StatusOK, api.StatusArchived, 20},
		{"unknown", "?status=unknown", http.StatusBadRequest, "", 0},
		{"maximum limit", "?limit=500", http.StatusOK, api.StatusActive, 500},
		{"over maximum limit", "?limit=501", http.StatusBadRequest, "", 0},
		{"empty limit", "?limit=", http.StatusBadRequest, "", 0},
		{"zero limit", "?limit=0", http.StatusBadRequest, "", 0},
		{"negative limit", "?limit=-1", http.StatusBadRequest, "", 0},
		{"minimum limit", "?limit=1", http.StatusOK, api.StatusActive, 1},
		{"malformed limit", "?limit=no", http.StatusBadRequest, "", 0},
		{"overflowing limit", "?limit=2147483648", http.StatusBadRequest, "", 0},
		{"empty offset", "?offset=", http.StatusBadRequest, "", 0},
		{"zero offset", "?offset=0", http.StatusOK, api.StatusActive, 20},
		{"negative offset", "?offset=-1", http.StatusBadRequest, "", 0},
		{"malformed offset", "?offset=no", http.StatusBadRequest, "", 0},
		{"invalid query escape", "?offset=%xx", http.StatusBadRequest, "", 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fake := &fakeWorkspaces{}
			router := NewRouter(fake, slog.New(slog.NewTextHandler(io.Discard, nil)))
			req := httptest.NewRequest(http.MethodGet, "/api/v1/workspaces"+tc.query, nil)
			resp := httptest.NewRecorder()
			router.ServeHTTP(resp, req)

			if resp.Code != tc.wantCode {
				t.Fatalf("got HTTP %d, want %d: %s", resp.Code, tc.wantCode, resp.Body.String())
			}
			if tc.wantCode == http.StatusBadRequest {
				var body errorResponse
				if err := json.Unmarshal(resp.Body.Bytes(), &body); err != nil || body.Error != api.ErrInvalidList.Error() {
					t.Fatalf("got response %s, want error %q", resp.Body.String(), api.ErrInvalidList.Error())
				}
				return
			}
			want := api.ListInput{Status: tc.wantFilter, Limit: tc.wantLimit}
			if fake.list != want {
				t.Fatalf("got list input %+v, want %+v", fake.list, want)
			}
		})
	}
}

func TestWorkspaceNameBinding(t *testing.T) {
	const base = "/api/v1/workspaces"
	for _, route := range []struct {
		method, path string
		success      int
	}{
		{http.MethodPost, base, http.StatusCreated},
		{http.MethodPatch, base + "/ws_test", http.StatusOK},
	} {
		t.Run(route.method, func(t *testing.T) {
			for _, tc := range []struct {
				name, body string
				status     int
				message    string
			}{
				{"missing name", `{}`, 400, api.ErrInvalidName.Error()},
				{"empty name", `{"name":""}`, 400, api.ErrInvalidName.Error()},
				{"null name", `{"name":null}`, 400, api.ErrInvalidName.Error()},
				{"maximum rune count", `{"name":"` + strings.Repeat("界", 128) + `"}`, route.success, ""},
				{"excess rune count", `{"name":"` + strings.Repeat("界", 129) + `"}`, 400, api.ErrInvalidName.Error()},
				{"malformed JSON", `{"name":`, 400, "invalid JSON request body"},
				{"wrong field type", `{"name":123}`, 400, "invalid JSON request body"},
				{"null body", `null`, 400, "invalid JSON request body"},
				{"array body", `[]`, 400, "invalid JSON request body"},
				{"trailing object", `{}{}`, 400, "invalid JSON request body"},
				{"trailing garbage", `{"name":"ok"}!`, 400, "invalid JSON request body"},
				{"trailing whitespace", "{\"name\":\"ok\"} \n", route.success, ""},
				{"oversized object", `{"name":"` + strings.Repeat("a", 1<<20) + `"}`, 413, "request body too large"},
				{"oversized trailing whitespace", `{"name":"ok"}` + strings.Repeat(" ", 1<<20), 413, "request body too large"},
			} {
				t.Run(tc.name, func(t *testing.T) {
					fake := &fakeWorkspaces{}
					router := NewRouter(fake, slog.New(slog.NewTextHandler(io.Discard, nil)))
					resp := httptest.NewRecorder()
					router.ServeHTTP(resp, httptest.NewRequest(route.method, route.path, strings.NewReader(tc.body)))
					if resp.Code != tc.status {
						t.Fatalf("got HTTP %d, want %d: %s", resp.Code, tc.status, resp.Body.String())
					}
					if tc.message == "" {
						if fake.nameCalls != 1 {
							t.Fatalf("got %d service calls, want 1", fake.nameCalls)
						}
						return
					}
					var body errorResponse
					if err := json.Unmarshal(resp.Body.Bytes(), &body); err != nil || body.Error != tc.message {
						t.Fatalf("got response %s, want error %q", resp.Body.String(), tc.message)
					}
					if fake.nameCalls != 0 {
						t.Fatal("invalid input reached the service")
					}
				})
			}
		})
	}
}
