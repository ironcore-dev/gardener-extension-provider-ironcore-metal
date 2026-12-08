// SPDX-FileCopyrightText: Contributors to the IronCore project
// SPDX-License-Identifier: Apache-2.0

//go:generate crd-ref-docs --source-path=. --config=../../../../hack/api-reference/config.yaml --renderer=markdown --templates-dir=$GARDENER_HACK_DIR/api-reference/template --log-level=ERROR --output-path=../../../../hack/api-reference/config.md

// +k8s:deepcopy-gen=package
// +k8s:conversion-gen=github.com/ironcore-dev/gardener-extension-provider-ironcore-metal/pkg/apis/config
// +k8s:openapi-gen=true
// +k8s:defaulter-gen=TypeMeta

// Package v1alpha1 contains the metal provider configuration API resources.
// +groupName=ironcore-metal.provider.extensions.config.gardener.cloud
package v1alpha1 // import "github.com/ironcore-dev/gardener-extension-provider-ironcore-metal/pkg/apis/config/v1alpha1"
