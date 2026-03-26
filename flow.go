package xtool

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/byted-apaas/server-common-go/structs"
	cUtils "github.com/byted-apaas/server-common-go/utils"
)

// UnmarshalFromFlowVariables 从流程参数中通过key来反序列化(仅供aPaaS1.0使用)
func UnmarshalFromFlowVariables(variables map[string]structs.CfVariable, key string, dist any) error {
	variable, ok := variables[key]
	if ok {
		// 反序列化
		err := json.Unmarshal([]byte(cUtils.ToString(variable.Value)), &dist)
		if err != nil {
			return err
		} else {
			return nil
		}
	} else {
		return errors.New(fmt.Sprintf("has no key - %s", key))
	}
}
