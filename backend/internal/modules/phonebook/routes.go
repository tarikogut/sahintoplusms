package phonebook

import (
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.RouterGroup, handler *Handler, authMiddleware gin.HandlerFunc) {
	phonebookGroup := router.Group("/phonebook")
	phonebookGroup.Use(authMiddleware)
	{
		phonebookGroup.POST("/contacts", handler.CreateContact)
		phonebookGroup.GET("/contacts", handler.ListContacts)
		phonebookGroup.GET("/contacts/search", handler.SearchContacts)
		phonebookGroup.GET("/contacts/:id", handler.GetContact)
		phonebookGroup.PUT("/contacts/:id", handler.UpdateContact)
		phonebookGroup.DELETE("/contacts/:id", handler.DeleteContact)
		phonebookGroup.POST("/import", handler.ImportContacts)
		phonebookGroup.GET("/export", handler.ExportContacts)

		phonebookGroup.POST("/groups", handler.CreateGroup)
		phonebookGroup.GET("/groups", handler.ListGroups)
		phonebookGroup.GET("/groups/:id", handler.GetGroup)
		phonebookGroup.PUT("/groups/:id", handler.UpdateGroup)
		phonebookGroup.DELETE("/groups/:id", handler.DeleteGroup)
	}
}
