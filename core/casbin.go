package core

import (
	"fmt"

	"github.com/casbin/casbin/v2"
	gormadapter "github.com/casbin/gorm-adapter/v3"
	"gorm.io/gorm"
)

func NewCasbinAdapter(db *gorm.DB) (*casbin.Enforcer, error) {
	adapter, err := gormadapter.NewAdapterByDB(db)
	if err != nil {
		return nil, err
	}
	e, err := casbin.NewEnforcer("./conf/model3.conf", adapter) // 可执行的文件下 使用相对路径
	if err != nil {
		return e, err
	}
	// m, err := model.NewModelFromFile("./testdata/model.pml")
	// e, _ := casbin.NewCachedEnforcer(m, adapter)
	// e.SetExpireTime(60 * 60

	err = e.LoadPolicy()
	if err != nil {
		return e, err
	}

	// tag: 设置管理员 1.model直接写admin 2.一般使用自定义函数 3.中间件直接跳过该策略验证
	e.AddFunction("isSuper", func(arguments ...interface{}) (i interface{}, e error) {
		if len(arguments) == 1 {
			user := arguments[0].(string)
			return IsSuperAdmin(user), nil
		}
		return nil, fmt.Errorf("isSuper error")
	})
	return e, nil
}

func IsSuperAdmin(userName string) bool {
	for _, user := range []string{"admin", "citybear"} {
		if user == userName {
			return true
		}
	}
	return false
}
