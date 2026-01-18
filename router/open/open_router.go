package open

import (
	"ferry/apis/process"
	"ferry/middleware"

	"github.com/gin-gonic/gin"
)

// 注册公共路由
func RegisterOpenRouter(v1 *gin.RouterGroup) {
	p := v1.Group("/work-order").Use(middleware.OpenAuth()).Use(middleware.AuthCheckRole())
	{
		// 注册开放接口创建工单路由
		p.POST("/create", process.CreateWorkOrder)
		p.GET("/process-structure", process.ProcessStructure)
	}
}
