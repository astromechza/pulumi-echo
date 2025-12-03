package echo

import (
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

type Args struct {
	Values pulumi.MapInput
}

type Component struct {
	pulumi.ResourceState
	Values pulumi.MapOutput `pulumi:"values"`
}

func NewComponent(ctx *pulumi.Context, name string, args *Args, opts ...pulumi.ResourceOption) (*Component, error) {
	comp := &Component{}
	err := ctx.RegisterComponentResource("custom:component:Echo", name, comp, opts...)
	if err != nil {
		return nil, err
	}
	comp.Values = args.Values.ToMapOutput()
	if err := ctx.RegisterResourceOutputs(comp, pulumi.Map{"values": comp.Values}); err != nil {
		return nil, err
	}
	return comp, nil
}
