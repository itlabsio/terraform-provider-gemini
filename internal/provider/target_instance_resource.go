package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/itlabsio/terraform-provider-gemini/internal/client"
)

type targetInstanceResource = instanceResource[targetInstanceModel, *targetInstanceModel]

var (
	_ resource.Resource                   = (*targetInstanceResource)(nil)
	_ resource.ResourceWithConfigure      = (*targetInstanceResource)(nil)
	_ resource.ResourceWithImportState    = (*targetInstanceResource)(nil)
	_ resource.ResourceWithValidateConfig = (*targetInstanceResource)(nil)
)

var restoreModes = []string{"recreate", "in_place", "in_place_per_db"}

func newTargetInstanceResource() resource.Resource {
	return &targetInstanceResource{
		role: "target",
		description: "Target-инстанс PostgreSQL на target-инстансе Gemini (в него восстанавливаются дампы). " +
			"Провайдер должен смотреть на target-инстанс Gemini (при обоих — через alias). " +
			"Базы появляются после discovery в UI.",
		nameDesc: "Уникальное имя.",
		extra: map[string]schema.Attribute{
			"restore_mode": schema.StringAttribute{
				Optional: true,
				Computed: true,
				Default:  stringdefault.StaticString("recreate"),
				Description: "Стратегия restore: recreate — RENAME→CREATE→накат→DROP старой (self-hosted); " +
					"in_place — накат --clean --if-exists в существующую базу (MDB); " +
					"in_place_per_db — как in_place, но под пользователем каждой базы. По умолчанию recreate.",
				Validators: []validator.String{stringvalidator.OneOf(restoreModes...)},
			},
			"restorable": schema.BoolAttribute{
				Optional: true,
				Computed: true,
				Default:  booldefault.StaticBool(true),
				Description: "Предохранитель: false запрещает любой restore (и автоматический, и ручной) " +
					"в базы инстанса; идущие прогоны доживают. По умолчанию true.",
			},
		},
	}
}

type targetInstanceModel struct {
	InstanceBase
	RestoreMode types.String `tfsdk:"restore_mode"`
	Restorable  types.Bool   `tfsdk:"restorable"`
}

func (m *targetInstanceModel) base() *InstanceBase { return &m.InstanceBase }

func (m *targetInstanceModel) extraInput(in *client.InstanceInput, _ instanceModel) {
	in.RestoreMode = m.RestoreMode.ValueString()
}

// afterWrite: restorable меняется отдельным PUT /instances/{id}/restorable
// (backend создаёт инстанс с restorable = true).
func (m *targetInstanceModel) afterWrite(ctx context.Context, c *client.Client, inst *client.Instance) (*client.Instance, error) {
	want := m.Restorable.ValueBool()
	if inst.Restorable == want {
		return inst, nil
	}
	return c.SetInstanceRestorable(ctx, inst.ID, want)
}

func (m *targetInstanceModel) fillExtra(inst *client.Instance) {
	m.RestoreMode = types.StringValue(inst.RestoreMode)
	m.Restorable = types.BoolValue(inst.Restorable)
}
