package util

import (
	"fmt"
	"hash/fnv"
	"regexp"
	"strconv"
	"strings"

	corev1 "k8s.io/api/core/v1"

	"github.com/pkg/errors"
)

func GenID(strs ...string) uint32 {
	s := strings.Join(strs, ",")
	h := fnv.New32a()
	_, _ = h.Write([]byte(s))
	return h.Sum32()
}

func ValidatePathParam(strs ...string) error {
	for _, s := range strs {
		if s == "" {
			return errors.New("missing path param")
		}
	}
	return nil
}

func EnsureValidK8sLabel(label string) error {
	K8sLabelRegex := regexp.MustCompile("(([A-Za-z0-9][-A-Za-z0-9_.]*)?[A-Za-z0-9])?")
	submatches := K8sLabelRegex.FindAllStringSubmatch(label, -1)
	if len(submatches) != 1 {
		return fmt.Errorf("%s is invalid (must consist of alphanumeric characters, '-', '_' or '.', and must start and end with an alphanumeric character)", label)
	}
	if len(label) > 63 {
		return fmt.Errorf("%s is invalid (max length is 63 characters)", label)
	}

	return nil
}

func ValidatePorts(ports string) error {
	splitPorts := []string{}
	if strings.Contains(ports, "-") {
		splitPorts = strings.Split(ports, "-")
		if len(splitPorts) != 2 {
			return errors.New("range ports should be specified like 100-200")
		}
	} else {
		splitPorts = strings.Split(ports, ",")
	}
	for _, p := range splitPorts {
		if _, err := strconv.Atoi(strings.TrimSpace(p)); err != nil {
			return errors.New("port must be a valid number")
		}
	}
	return nil
}

func GenerateNodeAffinity(logicClusterID string) *corev1.Affinity {
	nodeselector := corev1.NodeSelectorRequirement{
		Key:      GPULabelKey,
		Operator: corev1.NodeSelectorOpIn,
		Values:   []string{logicClusterID},
	}
	preferTerm := corev1.PreferredSchedulingTerm{
		Weight: 100,
		Preference: corev1.NodeSelectorTerm{
			MatchExpressions: []corev1.NodeSelectorRequirement{nodeselector},
		},
	}
	return &corev1.Affinity{
		NodeAffinity: &corev1.NodeAffinity{
			PreferredDuringSchedulingIgnoredDuringExecution: []corev1.PreferredSchedulingTerm{preferTerm},
		},
	}
}

// Int64Ptr Create int64 pointer from constant
func Int64Ptr(x int64) *int64 {
	return &x
}

// Int32Ptr Create int32 pointer from constant
func Int32Ptr(x int32) *int32 {
	return &x
}

// BoolPtr Create bool pointer from constant
func BoolPtr(b bool) *bool {
	return &b
}
