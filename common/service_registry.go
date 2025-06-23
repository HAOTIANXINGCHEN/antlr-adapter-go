package common

import (
	"errors"
	"reflect"
	"sync"
)

type ServiceRegistry struct {
	services map[string]interface{}
	mutex    sync.RWMutex
}

var registry *ServiceRegistry
var once sync.Once

// 单例获取
func GetRegistry() *ServiceRegistry {
	once.Do(func() {
		registry = &ServiceRegistry{
			services: make(map[string]interface{}),
		}
	})
	return registry
}

// 注册服务，name建议用类型名
func (r *ServiceRegistry) Register(name string, svc interface{}) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.services[name] = svc
}

// 获取服务，根据类型
func (r *ServiceRegistry) GetByName(name string) (interface{}, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()
	svc, ok := r.services[name]
	if !ok {
		return nil, errors.New("service not found: " + name)
	}
	return svc, nil
}

// 泛型获取（Go1.18+）
func GetService[T any]() (T, error) {
	var zero T
	reg := GetRegistry()
	typeName := reflect.TypeOf(zero).String()
	svc, err := reg.GetByName(typeName)
	if err != nil {
		return zero, err
	}
	tSvc, ok := svc.(T)
	if !ok {
		return zero, errors.New("type assertion failed for: " + typeName)
	}
	return tSvc, nil
}
