package echo

import (
	"reflect"
	"testing"

	"github.com/pulumi/pulumi/sdk/v3/go/common/resource"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

type mocks int

func (m mocks) NewResource(args pulumi.MockResourceArgs) (string, resource.PropertyMap, error) {
	return args.Name + "_id", args.Inputs, nil
}

func (m mocks) Call(args pulumi.MockCallArgs) (resource.PropertyMap, error) {
	return args.Args, nil
}

func TestEchoComponent(t *testing.T) {
	err := pulumi.RunErr(func(ctx *pulumi.Context) error {
		echo, err := NewComponent(ctx, "test-echo", &Args{
			Values: pulumi.Map{
				"x": pulumi.String("y"),
			},
		})
		if err != nil {
			return err
		}

		echo.Values.ApplyT(func(actual map[string]interface{}) error {
			expected := map[string]interface{}{"x": "y"}
			if !reflect.DeepEqual(actual, expected) {
				t.Errorf("Expected message '%s', but got '%s'", expected, actual)
			}
			return nil
		})

		return nil
	}, pulumi.WithMocks("project", "stack", mocks(0)))

	if err != nil {
		t.Fatalf("Pulumi RunErr failed: %v", err)
	}
}
