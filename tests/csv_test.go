package tests

import (
	"fmt"
	"log"
	"testing"

	"github.com/alecthomas/assert/v2"
	"github.com/casbin/casbin/v2"
)

func TestACL(t *testing.T) {
	e, err := casbin.NewEnforcer("../conf/model.conf", "../conf/policy.csv")
	if err != nil {
		log.Fatal("创建策略引擎失败: ", err)
	}
	tests := [][]interface{}{
		{"zhangsan", "web1", "read"},
		{"zhangsan", "web1", "write"},
		{"zhangsan", "web2", "read"},
		{"zhangsan", "web2", "write"},
		{"zhangsan", "webx", "write"},
		{"lisi", "web1", "read"},
		{"lisi", "web2", "read"},
		{"root", "web1", "read"},
		{"root", "webx", "update"},
	}
	expected := []bool{true, true, true, true, false, true, false, true, true}

	for i := 0; i < len(tests); i++ {
		ok, err := e.Enforce(tests[i]...)
		fmt.Println(tests[i], ok)
		if err != nil {
			t.Fatalf("请求: %v 对应的期待是是: %t, 发生错误: %s", tests[i], expected[i], err)
		}
		assert.Equal(t, expected[i], ok)
	}
}

func TestRBAC(t *testing.T) {
	e, err := casbin.NewEnforcer("../conf/model2.conf", "../conf/policy2.csv")
	if err != nil {
		log.Fatal("创建策略引擎失败: ", err)
	}
	tests := [][]interface{}{
		{"zhangsan", "web1", "read", true},
		{"zhangsan", "web2", "read", true},
		{"zhangsan", "web1", "write", false},
		{"lisi", "web1", "write", true},
		{"lisi", "web2", "write", true},
		{"lisi", "web1", "read", false},
		{"wangwu", "web1", "read", true},
		{"wangwu", "web1", "read", true},
		{"zhaoliu", "web1", "read", true},
		{"zhaoliu", "web2", "write", true},
	}

	for i := 0; i < len(tests); i++ {
		ok, err := e.Enforce(tests[i][:3]...)
		fmt.Println(tests[i], tests[i][3])
		if err != nil {
			t.Fatalf("请求: %v 对应的期待是是: %t, 发生错误: %s", tests[i], tests[i][3], err)
		}
		assert.Equal(t, tests[i][3].(bool), ok)
	}
}
