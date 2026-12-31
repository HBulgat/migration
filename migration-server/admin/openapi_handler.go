package admin

import (
	"net/http"

	"github.com/HBulgat/migration-server/openapi"
	"github.com/gin-gonic/gin"
)

// OpenAPIHandler 直接从进程内存中的 *openapi.Spec 实时输出 OpenAPI 3.0.3 文档，零本地文件依赖。
type OpenAPIHandler struct {
	spec *openapi.Spec
}

// NewOpenAPIHandler 创建纯内存 OpenAPI 处理器。
func NewOpenAPIHandler(spec *openapi.Spec) *OpenAPIHandler {
	return &OpenAPIHandler{spec: spec}
}

// ServeJSON 公开只读返回实时生成的 OpenAPI 3.0.3 JSON。
func (h *OpenAPIHandler) ServeJSON(c *gin.Context) {
	data, err := h.spec.JSON()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.Header("Cache-Control", "no-cache")
	c.Data(http.StatusOK, "application/json; charset=utf-8", data)
}

// ServeYAML 公开只读返回实时生成的 OpenAPI 3.0.3 YAML。
func (h *OpenAPIHandler) ServeYAML(c *gin.Context) {
	data, err := h.spec.YAML()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.Header("Cache-Control", "no-cache")
	c.Data(http.StatusOK, "application/yaml; charset=utf-8", data)
}
