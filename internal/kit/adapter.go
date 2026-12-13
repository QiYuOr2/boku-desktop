package kit

import (
	"fmt"
	"slices"
	"time"

	"boku/internal/domain"
)

// ProviderIDOf returns result.ProviderID when present, otherwise fallback.
func ProviderIDOf(result domain.FetchResult, fallback string) string {
	if result.ProviderID != "" {
		return result.ProviderID
	}
	return fallback
}

// BadResponse wraps a malformed provider response into domain.BadResponseError
// with a bounded payload snippet.
func BadResponse(result domain.FetchResult, fallbackProviderID, format string, args ...any) error {
	return &domain.BadResponseError{
		ProviderID: ProviderIDOf(result, fallbackProviderID),
		Endpoint:   result.Endpoint,
		HTTPStatus: result.HTTPStatus,
		Reason:     fmt.Sprintf(format, args...),
		Snippet:    domain.Snippet(result.Payload),
	}
}

// ObservationSpec configures how a provider adapter selects and validates metric keys.
type ObservationSpec struct {
	RequestedKeys        []string
	AllMetrics           []domain.Metric
	OptionalKeys         []string
	Lookup               func(string) (domain.Metric, bool)
	FilterEmptyToPresent bool
}

// BuildObservations maps requested metric keys and parsed values into validated
// domain.Observation entries.
func BuildObservations(
	spec ObservationSpec,
	values map[string]domain.Value,
	observedAt time.Time,
) ([]domain.Observation, error) {
	keys := append([]string(nil), spec.RequestedKeys...)
	if len(keys) == 0 {
		for _, metric := range spec.AllMetrics {
			if !spec.FilterEmptyToPresent {
				keys = append(keys, metric.Key)
				continue
			}
			if _, ok := values[metric.Key]; ok {
				keys = append(keys, metric.Key)
			}
		}
	} else {
		for _, key := range spec.OptionalKeys {
			if _, ok := values[key]; ok && !slices.Contains(keys, key) {
				keys = append(keys, key)
			}
		}
	}

	built := make([]domain.Observation, 0, len(keys))
	for _, key := range keys {
		metric, ok := spec.Lookup(key)
		if !ok {
			return nil, fmt.Errorf("the panel asks for metric %q, which this provider does not report", key)
		}
		value, ok := values[key]
		if !ok {
			return nil, fmt.Errorf("the response has no value for metric %q", key)
		}
		if !value.Matches(metric.ValueType) {
			return nil, fmt.Errorf("metric %q is not the %s this response carries", key, metric.ValueType)
		}
		built = append(built, domain.Observation{
			MetricKey:  key,
			Value:      value,
			ObservedAt: observedAt,
		})
	}
	return built, nil
}
