package httpapi

import (
	"net/http"
	"strconv"
	"strings"
)

// pathParam 从请求路径中提取命名段，例如 /runs/{id}/measurements 中的 id。
// 实际段位置由路由器在注册时绑定到上下文键。
func pathParam(r *http.Request, name string) string {
	if v := r.PathValue(name); v != "" {
		return v
	}
	return ""
}

// queryInt 读取查询参数并转为整数，缺失或非法时返回默认值。
func queryInt(r *http.Request, name string, def int) int {
	raw := r.URL.Query().Get(name)
	if raw == "" {
		return def
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		return def
	}
	return v
}

// allowMethods 是中间件，仅放行指定方法，其余返回 405。
func allowMethods(next http.Handler, methods ...string) http.Handler {
	allowed := make(map[string]struct{}, len(methods))
	for _, m := range methods {
		allowed[strings.ToUpper(m)] = struct{}{}
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := allowed[strings.ToUpper(r.Method)]; !ok {
			w.Header().Set("Allow", strings.Join(methods, ", "))
			writeJSON(w, http.StatusMethodNotAllowed, errorResponse{
				Error: "method not allowed",
				Code:  "method_not_allowed",
			})
			return
		}
		next.ServeHTTP(w, r)
	})
}

// route 定义单条路由的匹配条件与处理器。
type route struct {
	pattern string
	handler http.Handler
}

// Router 是基于 Go 1.22+ ServeMux 的轻量路由封装，
// 额外提供方法过滤与统一错误日志。
type Router struct {
	mux      *http.ServeMux
	handlers *Handlers
}

// NewRouter 构造路由器并注册所有业务路由。
func NewRouter(h *Handlers) *Router {
	mux := http.NewServeMux()
	r := &Router{mux: mux, handlers: h}
	r.register()
	return r
}

// register 注册全部路由，集中维护便于核对接口完整性。
func (r *Router) register() {
	mux := r.mux
	h := r.handlers
	mux.HandleFunc("GET /healthz", h.Healthz)
	mux.HandleFunc("GET /devices", h.ListDevices)
	mux.HandleFunc("POST /devices", h.CreateDevice)
	mux.HandleFunc("GET /devices/{id}", h.GetDevice)
	mux.HandleFunc("GET /runs", h.ListRuns)
	mux.HandleFunc("POST /runs", h.CreateRun)
	mux.HandleFunc("GET /runs/{id}", h.GetRun)
	mux.HandleFunc("POST /runs/{id}/measurements", h.RecordMeasurement)
	mux.HandleFunc("POST /runs/{id}/review", h.ReviewRun)
	mux.HandleFunc("GET /runs/{id}/summary", h.RunSummary)
	mux.HandleFunc("GET /runs/{id}/timeline", h.RunTimeline)
	mux.HandleFunc("GET /events", h.LatestEvents)
	mux.HandleFunc("POST /demo/measurement-workflow", h.DemoMeasurementWorkflow)
	mux.HandleFunc("POST /demo/review-workflow", h.DemoReviewWorkflow)
}

// ServeHTTP 实现 http.Handler。
func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	r.mux.ServeHTTP(w, req)
}

// Mux 返回底层 ServeMux，便于测试或扩展。
func (r *Router) Mux() *http.ServeMux { return r.mux }
