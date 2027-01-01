package helpers

import "golang-project/backend-gis/models"

func GetPermissionMap(roles []models.Role) map[string]bool {
	permissionsMap := make(map[string]bool)

	for _, role := range roles {
		for _, perm := range role.Permissions {
			permissionsMap[perm.Name] = true
		}
	}

	return permissionsMap
}
