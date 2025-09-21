package controllers

import (
	"fmt"
	"go-crud-articles/data"
	"net/http"
	"path"

	"github.com/gin-gonic/gin"
)

// ==============================
// HANDLER HALAMAN
// ==============================

// Index page
func Index(c *gin.Context) {
	renderPage("index.html", c)
}

func Users(c *gin.Context) {
	renderPage("users.html", c)
}

// ==============================
// HELPER SIDEBAR
// ==============================

// Mark active recursively
func markActive(items []data.MenuItem, currentPath string) bool {
	activeFound := false
	for i := range items {
		itemPath := path.Clean(items[i].Link)
		childActive := false

		if len(items[i].Children) > 0 {
			childActive = markActive(items[i].Children, currentPath)
		}

		if itemPath == currentPath || childActive {
			items[i].Active = true
			activeFound = true
		} else {
			items[i].Active = false
		}
	}
	return activeFound
}

// Filter sidebar by user role
func filterSidebarByRole(items []data.MenuItem, role string) []data.MenuItem {
	var filtered []data.MenuItem
	for _, item := range items {
		if contains(item.Roles, role) || len(item.Roles) == 0 {
			newItem := item
			if len(item.Children) > 0 {
				newItem.Children = filterSidebarByRole(item.Children, role)
			}
			// Hanya include parent jika dia sendiri ada atau punya children setelah filter
			if len(newItem.Children) > 0 || contains(newItem.Roles, role) || len(newItem.Roles) == 0 {
				filtered = append(filtered, newItem)
			}
		}
	}
	return filtered
}

func contains(slice []string, val string) bool {
	for _, s := range slice {
		if s == val {
			return true
		}
	}
	return false
}

// ==============================
// RENDER PAGE
// ==============================

func renderPage(templateName string, c *gin.Context) {
	role := "root"
	sidebar := filterSidebarByRole(data.SidebarMenu, role)
	currentPath := path.Clean(c.Request.URL.Path)
	markActive(sidebar, currentPath)

	// Debug
	fmt.Println("Current path:", currentPath)
	for _, item := range sidebar {
		fmt.Println(item.Title, "Active:", item.Active)
		for _, child := range item.Children {
			fmt.Println(" -", child.Title, "Active:", child.Active)
		}
	}

	c.HTML(http.StatusOK, templateName, gin.H{
		"sidebar": sidebar,
		"role":    role,
		"Title":   "Admin Panel",
	})
}
