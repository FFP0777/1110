package validator

import (
	"fmt"
	"lightpay-backend/internal/domain/entities"
)

// ValidateAbacPolicies 驗證ABAC策略格式
func ValidateAbacPolicies(policies entities.AbacPolicies) error {
	if policies == nil {
		return fmt.Errorf("ABAC策略不能為空")
	}

	// 取得型別安全的元資料進行驗證
	metadata := entities.GetTypedAbacMetadata()

	// 將元資料轉換為字串陣列以便檢查
	var availableResources []string
	for _, resource := range metadata.AvailableResources {
		availableResources = append(availableResources, string(resource))
	}

	var availableActions []string
	for _, action := range metadata.AvailableActions {
		availableActions = append(availableActions, string(action))
	}

	var availableTargets []string
	for _, target := range metadata.AvailableTargets {
		availableTargets = append(availableTargets, string(target))
	}

	for resource, permission := range policies {
		// 驗證資源名稱
		if !contains(availableResources, resource) {
			return fmt.Errorf("無效的資源名稱: %s", resource)
		}

		// 驗證目標類型
		if !contains(availableTargets, permission.Target) {
			return fmt.Errorf("資源 %s 的目標類型無效: %s", resource, permission.Target)
		}

		// 驗證動作
		if len(permission.Actions) == 0 {
			return fmt.Errorf("資源 %s 的動作列表不能為空", resource)
		}

		for _, action := range permission.Actions {
			if !contains(availableActions, action) {
				return fmt.Errorf("資源 %s 的動作無效: %s", resource, action)
			}
		}
	}

	return nil
}

// contains 檢查切片中是否包含指定元素
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
