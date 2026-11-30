// SPDX-FileCopyrightText: 2024 The Crossplane Authors <https://crossplane.io>
// SPDX-FileCopyrightText: 2026 Nik Ogura <nik.ogura@gmail.com>
//
// SPDX-License-Identifier: Apache-2.0

package config

import (
	"github.com/crossplane/upjet/v2/pkg/config"
)

// ExternalNameConfigs contains all external name configurations for this
// provider. Every Rootly resource is identified by an API-assigned ID (a
// UUID), so nothing here can be named in advance: the external name is
// always learned from the provider after creation. This map is also the
// provider's scope -- only resources listed here are generated.
var ExternalNameConfigs = map[string]config.ExternalName{
	tfTeam:                                   config.IdentifierFromProvider,
	tfEscalationPolicy:                       config.IdentifierFromProvider,
	tfEscalationLevel:                        config.IdentifierFromProvider,
	tfEscalationPath:                         config.IdentifierFromProvider,
	tfSchedule:                               config.IdentifierFromProvider,
	tfScheduleRotation:                       config.IdentifierFromProvider,
	tfScheduleRotationUser:                   config.IdentifierFromProvider,
	tfHeartbeat:                              config.IdentifierFromProvider,
	tfAlertsSource:                           config.IdentifierFromProvider,
	tfAlertRoute:                             config.IdentifierFromProvider,
	tfAlertUrgency:                           config.IdentifierFromProvider,
	tfService:                                config.IdentifierFromProvider,
	tfFunctionality:                          config.IdentifierFromProvider,
	tfIncidentType:                           config.IdentifierFromProvider,
	tfSeverity:                               config.IdentifierFromProvider,
	tfWorkflowAlert:                          config.IdentifierFromProvider,
	tfWorkflowIncident:                       config.IdentifierFromProvider,
	tfWorkflowTaskCreateIncident:             config.IdentifierFromProvider,
	tfWorkflowTaskPublishIncident:            config.IdentifierFromProvider,
	tfWorkflowTaskPageRootlyOnCallResponders: config.IdentifierFromProvider,
	tfWorkflowTaskUpdateIncident:             config.IdentifierFromProvider,
	tfStatusPage:                             config.IdentifierFromProvider,
	tfStatusPageComponent:                    config.IdentifierFromProvider,
	tfStatusPageComponentGroup:               config.IdentifierFromProvider,
}

// ExternalNameConfigurations applies the external name configs listed in the
// table ExternalNameConfigs.
func ExternalNameConfigurations() (opt config.ResourceOption) {
	opt = func(r *config.Resource) {
		if e, ok := ExternalNameConfigs[r.Name]; ok {
			r.ExternalName = e
		}
	}
	return opt
}

// ExternalNameConfigured returns the list of all resources whose external
// name is configured manually.
func ExternalNameConfigured() (list []string) {
	list = make([]string, len(ExternalNameConfigs))
	i := 0
	for name := range ExternalNameConfigs {
		// $ is added to match the exact string since the format is regex.
		list[i] = name + "$"
		i++
	}
	return list
}
