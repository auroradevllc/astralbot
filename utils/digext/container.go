package digext

import (
	"go.uber.org/dig"
)

type DependencyContainer interface {
	Scope(name string, opts ...dig.ScopeOption) *dig.Scope
}

type Option func(*Container)

func WithFailFunc(f func(error)) Option {
	return func(c *Container) {
		c.failFunc = f
	}
}

type Container struct {
	*dig.Container
	failFunc func(error)
}

func New(opts ...Option) *Container {
	c := &Container{
		Container: dig.New(),
	}

	for _, opt := range opts {
		opt(c)
	}

	return c
}

func (c *Container) MustProvide(constructor interface{}, opts ...dig.ProvideOption) {
	err := c.Provide(constructor, opts...)

	if err != nil {
		c.invokeFailure(err)
	}
}

func (c *Container) Provides(values ...any) {
	for _, v := range values {
		err := c.Provide(v)

		if err != nil {
			c.invokeFailure(err)
		}
	}
}

func (c *Container) MustInvoke(values ...any) {
	for _, v := range values {
		err := c.Invoke(v)

		if err != nil {
			c.invokeFailure(err)
		}
	}
}

func (c *Container) invokeFailure(err error) {
	if c.failFunc != nil {
		c.failFunc(err)
	} else {
		panic(err)
	}
}
