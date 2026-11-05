package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/itlabsio/terraform-provider-gemini/internal/client"
)

type sourceInstanceResource = instanceResource[sourceInstanceModel, *sourceInstanceModel]

var (
	_ resource.Resource                   = (*sourceInstanceResource)(nil)
	_ resource.ResourceWithConfigure      = (*sourceInstanceResource)(nil)
	_ resource.ResourceWithImportState    = (*sourceInstanceResource)(nil)
	_ resource.ResourceWithValidateConfig = (*sourceInstanceResource)(nil)
)

func newSourceInstanceResource() resource.Resource {
	return &sourceInstanceResource{
		role: "source",
		description: "Source-инстанс PostgreSQL на source-инстансе Gemini (с него снимаются дампы). " +
			"Базы появляются после discovery в UI.",
		nameDesc: "Уникальное имя; задаёт S3-префикс дампов (<name>/<база>).",
		extra: map[string]schema.Attribute{
			"downloadable": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
				Description: "Разрешить админам проекта скачивать дампы баз инстанса (presigned-ссылки). По умолчанию false.",
			},
		},
	}
}

type sourceInstanceModel struct {
	InstanceBase
	Downloadable types.Bool `tfsdk:"downloadable"`
}

func (m *sourceInstanceModel) base() *InstanceBase { return &m.InstanceBase }

// extraInput: backend создаёт инстанс с downloadable = false, поэтому поле шлём
// только при true на создании или при изменении — конфиги без него работают и
// со старым backend'ом (строгий JSON).
func (m *sourceInstanceModel) extraInput(in *client.InstanceInput, prior instanceModel) {
	p, _ := prior.(*sourceInstanceModel)
	if (p == nil && m.Downloadable.ValueBool()) || (p != nil && !m.Downloadable.Equal(p.Downloadable)) {
		in.Downloadable = m.Downloadable.ValueBoolPointer()
	}
}

func (m *sourceInstanceModel) afterWrite(_ context.Context, _ *client.Client, inst *client.Instance) (*client.Instance, error) {
	return inst, nil
}

func (m *sourceInstanceModel) fillExtra(inst *client.Instance) {
	m.Downloadable = types.BoolValue(inst.Downloadable)
}
