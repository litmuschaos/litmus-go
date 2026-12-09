package common

import (
	apiv1 "k8s.io/api/core/v1"
)

// objectNameField is the node field a node selector term matches by name.
const objectNameField = "metadata.name"

// HelperNodeAffinity returns the affinity that places a helper pod on the
// given node through the scheduler: a required node affinity on the node's
// name, as Kubernetes does for DaemonSet pods. Setting spec.nodeName instead
// bypasses the scheduler, and clusters whose admission control denies
// spec.nodeName (a ValidatingAdmissionPolicy or Kyverno policy restricting
// node selection) then reject the helper. It returns nil when no node is
// given, leaving the helper to the scheduler as an empty spec.nodeName did.
func HelperNodeAffinity(nodeName string) *apiv1.Affinity {
	if nodeName == "" {
		return nil
	}
	return &apiv1.Affinity{
		NodeAffinity: &apiv1.NodeAffinity{
			RequiredDuringSchedulingIgnoredDuringExecution: &apiv1.NodeSelector{
				NodeSelectorTerms: []apiv1.NodeSelectorTerm{
					{
						MatchFields: []apiv1.NodeSelectorRequirement{
							{
								Key:      objectNameField,
								Operator: apiv1.NodeSelectorOpIn,
								Values:   []string{nodeName},
							},
						},
					},
				},
			},
		},
	}
}

// helperNoScheduleToleration lets a helper placed by HelperNodeAffinity onto
// a node with NoSchedule taints, a cordoned node (node.kubernetes.io/
// unschedulable) included, as spec.nodeName did. NoExecute taints still
// apply, as they did with spec.nodeName.
var helperNoScheduleToleration = apiv1.Toleration{
	Operator: apiv1.TolerationOpExists,
	Effect:   apiv1.TaintEffectNoSchedule,
}

// HelperTolerations returns the given tolerations of a helper pod with the
// toleration of every NoSchedule taint added, so that a helper placed by
// HelperNodeAffinity lands on its node whenever spec.nodeName would have.
// The given slice is not modified.
func HelperTolerations(tolerations []apiv1.Toleration) []apiv1.Toleration {
	result := make([]apiv1.Toleration, 0, len(tolerations)+1)
	result = append(result, tolerations...)
	for _, t := range tolerations {
		if t.MatchToleration(&helperNoScheduleToleration) {
			return result
		}
	}
	return append(result, helperNoScheduleToleration)
}
