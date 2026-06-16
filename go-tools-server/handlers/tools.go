package handlers

import (
	"net/http"

	"go-tools-server/tools"

	"github.com/gin-gonic/gin"
)

// ListTools handles GET /tools
func ListTools(c *gin.Context) {
	defs := make([]tools.ToolDefinition, 0, len(tools.Registry))
	for _, def := range tools.Registry {
		defs = append(defs, def)
	}
	c.JSON(http.StatusOK, defs)
}

// ExecuteTool handles POST /tools/:name/execute
func ExecuteTool(c *gin.Context) {
	name := c.Param("name")

	if _, ok := tools.Registry[name]; !ok {
		c.JSON(http.StatusNotFound, tools.ExecuteResponse{
			Error: "找不到 tool: " + name,
		})
		return
	}

	var req tools.ExecuteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, tools.ExecuteResponse{
			Error: "無效的請求 body: " + err.Error(),
		})
		return
	}

	result, err := tools.Execute(name, req.Parameters)
	if err != nil {
		c.JSON(http.StatusOK, tools.ExecuteResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, tools.ExecuteResponse{Result: result})
}
