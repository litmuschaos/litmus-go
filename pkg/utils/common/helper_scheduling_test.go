package common

import (
	"testing"

	"github.com/stretchr/testify/assert"
	apiv1 "k8s.io/api/core/v1"
)

func TestHelperNodeAffinity(t *testing.T) {
	affinity := HelperNodeAffinity("worker-1")
	if assert.NotNil(t, affinity) && assert.NotNil(t, affinity.NodeAffinity) {
		required := affinity.NodeAffinity.RequiredDuringSchedulingIgnoredDuringExecution
		if assert.NotNil(t, required) && assert.Len(t, required.NodeSelectorTerms, 1) {
			term := required.NodeSelectorTerms[0]
			assert.Empty(t, term.MatchExpressions)
			assert.Equal(t, []apiv1.NodeSelectorRequirement{
				{Key: "metadata.name", Operator: apiv1.NodeSelectorOpIn, Values: []string{"worker-1"}},
			}, term.MatchFields)
		}
		assert.Nil(t, affinity.NodeAffinity.PreferredDuringSchedulingIgnoredDuringExecution)
		assert.Nil(t, affinity.PodAffinity)
		assert.Nil(t, affinity.PodAntiAffinity)
	}

	assert.Nil(t, HelperNodeAffinity(""), "no node: left to the scheduler")
}

func TestHelperTolerations(t *testing.T) {
	noSchedule := apiv1.Toleration{Operator: apiv1.TolerationOpExists, Effect: apiv1.TaintEffectNoSchedule}

	t.Run("none given", func(t *testing.T) {
		assert.Equal(t, []apiv1.Toleration{noSchedule}, HelperTolerations(nil))
	})

	t.Run("the given ones are kept and not modified", func(t *testing.T) {
		seconds := int64(120)
		given := []apiv1.Toleration{
			{Key: "node.kubernetes.io/not-ready", Operator: apiv1.TolerationOpExists, Effect: apiv1.TaintEffectNoExecute, TolerationSeconds: &seconds},
			{Key: "dedicated", Operator: apiv1.TolerationOpEqual, Value: "telco", Effect: apiv1.TaintEffectNoSchedule},
		}
		before := append([]apiv1.Toleration(nil), given...)
		got := HelperTolerations(given)
		assert.Equal(t, append(append([]apiv1.Toleration(nil), before...), noSchedule), got)
		assert.Equal(t, before, given)
	})

	t.Run("not added twice", func(t *testing.T) {
		given := []apiv1.Toleration{noSchedule}
		assert.Equal(t, []apiv1.Toleration{noSchedule}, HelperTolerations(given))
	})

	t.Run("tolerates every NoSchedule taint, a cordon included, but no NoExecute taint", func(t *testing.T) {
		tolerations := HelperTolerations(nil)
		tolerated := func(taint apiv1.Taint) bool {
			for i := range tolerations {
				if tolerations[i].ToleratesTaint(&taint) {
					return true
				}
			}
			return false
		}
		assert.True(t, tolerated(apiv1.Taint{Key: "node.kubernetes.io/unschedulable", Effect: apiv1.TaintEffectNoSchedule}))
		assert.True(t, tolerated(apiv1.Taint{Key: "dedicated", Value: "telco", Effect: apiv1.TaintEffectNoSchedule}))
		assert.False(t, tolerated(apiv1.Taint{Key: "node.kubernetes.io/unreachable", Effect: apiv1.TaintEffectNoExecute}))
		assert.False(t, tolerated(apiv1.Taint{Key: "dedicated", Value: "telco", Effect: apiv1.TaintEffectPreferNoSchedule}))
	})
}
