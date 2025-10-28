/*
Copyright 2022 The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package resourceskus

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/openshift/machine-api-provider-azure/pkg/cloud/azure"
	"github.com/openshift/machine-api-provider-azure/pkg/cloud/azure/actuators"
	"k8s.io/klog/v2"
)

type ResourceSkusServiceBuilderFuncType func(*actuators.MachineScope) azure.Service

type Service struct {
	cache *Cache
	scope *actuators.MachineScope
}

// NewService creates a new groups service.
func NewService(scope *actuators.MachineScope) azure.Service {
	azureClients := actuators.AzureClients{
		SubscriptionID:          scope.SubscriptionID,
		Authorizer:              scope.Authorizer,
		ResourceManagerEndpoint: scope.ResourceManagerEndpoint,
	}
	cache, err := GetCache(azureClients, scope.Location())
	if err != nil {
		// Can't return error here, because ot he interface constraint. Nil cache is checked in the get function.
		klog.Errorf("Could not create resourceSKUs service: %v", err)
	}
	return &Service{
		cache: cache,
		scope: scope,
	}
}

// Spec holds search criteria for a SKU.
type Spec struct {
	Name         string
	ResourceType ResourceType
}

// Get returns SKU for given name and resourceType from the cache.
func (service *Service) Get(ctx context.Context, spec azure.Spec) (interface{}, error) {
	if service.cache == nil {
		return nil, fmt.Errorf("resourceSKUs service cache is not initialized")
	}
	skuSpec := spec.(Spec)

	if strings.EqualFold(skuSpec.Name, "Standard_ND96isr_H100_v5") {
		var h100Sku SKU

		err := json.Unmarshal([]byte(`{
"capabilities": [
	{
	"name": "MaxResourceVolumeMB",
	"value": "1048576"
	},
	{
	"name": "OSVhdSizeMB",
	"value": "1047552"
	},
	{
	"name": "vCPUs",
	"value": "96"
	},
	{
	"name": "MemoryPreservingMaintenanceSupported",
	"value": "False"
	},
	{
	"name": "HyperVGenerations",
	"value": "V2"
	},
	{
	"name": "DiskControllerTypes",
	"value": "SCSI,NVMe"
	},
	{
	"name": "SupportedCapacityReservationTypes",
	"value": "Block"
	},
	{
	"name": "SupportedEphemeralOSDiskPlacements",
	"value": "ResourceDisk,CacheDisk"
	},
	{
	"name": "MemoryGB",
	"value": "1900"
	},
	{
	"name": "MaxDataDiskCount",
	"value": "16"
	},
	{
	"name": "CpuArchitectureType",
	"value": "x64"
	},
	{
	"name": "LowPriorityCapable",
	"value": "True"
	},
	{
	"name": "PremiumIO",
	"value": "True"
	},
	{
	"name": "VMDeploymentTypes",
	"value": "IaaS"
	},
	{
	"name": "vCPUsConstraintsAllowed",
	"value": "1, 2, 4, 6, 8, 10, 12, 15, 16, 18, 20, 24, 28, 30, 32, 36, 40, 44, 45, 48, 60, 64, 72, 80, 88, 96"
	},
	{
	"name": "vCPUsAvailable",
	"value": "96"
	},
	{
	"name": "GPUs",
	"value": "8"
	},
	{
	"name": "vCPUsPerCore",
	"value": "1"
	},
	{
	"name": "CachedDiskBytes",
	"value": "1099511627776"
	},
	{
	"name": "UncachedDiskIOPS",
	"value": "80000"
	},
	{
	"name": "UncachedDiskBytesPerSecond",
	"value": "1200000000"
	},
	{
	"name": "NvmeDiskSizeInMiB",
	"value": "29296875"
	},
	{
	"name": "NvmeSizePerDiskInMiB",
	"value": "3662109"
	},
	{
	"name": "EphemeralOSDiskSupported",
	"value": "True"
	},
	{
	"name": "EncryptionAtHostSupported",
	"value": "True"
	},
	{
	"name": "CapacityReservationSupported",
	"value": "True"
	},
	{
	"name": "AcceleratedNetworkingEnabled",
	"value": "True"
	},
	{
	"name": "RdmaEnabled",
	"value": "True"
	},
	{
	"name": "MaxNetworkInterfaces",
	"value": "8"
	},
	{
	"name": "UltraSSDAvailable",
	"value": "True"
	}
],
"family": "standardNDSH100v5Family",
"locationInfo": [
	{
	"location": "Eastus2euap",
	"zoneDetails": [],
	"zones": []
	}
],
"locations": [
	"Eastus2euap"
],
"name": "Standard_ND96isr_H100_v5",
"resourceType": "virtualMachines",
"restrictions": [],
"size": "ND96isr_H100_v5",
"tier": "Standard"
}`), &h100Sku)

		if err != nil {
			return nil, fmt.Errorf("failed to unmarshal hardcoded SKU Standard_ND96isr_H100_v5: %v", err)
		}

		return h100Sku, nil
	}
	sku, err := service.cache.Get(ctx, skuSpec.Name, skuSpec.ResourceType)

	if err != nil {
		return nil, err
	}

	return sku, nil
}

// CreateOrUpdate no-op.
func (s *Service) CreateOrUpdate(ctx context.Context, spec azure.Spec) error {
	// Not implemented since there is nothing to create or update
	return nil
}

// Delete no-op.
func (s *Service) Delete(ctx context.Context, spec azure.Spec) error {
	// Not implemented since there is nothing to delete
	return nil
}
