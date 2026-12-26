package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
)

const (
	onCallTypeInboundEmail    = "inbound_email"
	onCallTypeGrafanaAlerting = "grafana_alerting"

	onCallPhaseBuilding            = "Building"
	onCallPhaseCancelling          = "Cancelling"
	onCallPhasePrepared            = "Prepared"
	onCallPhaseRetiringRoute       = "RetiringRoute"
	onCallPhaseRetiringIntegration = "RetiringIntegration"

	onCallDispositionPromotion    = "promotion"
	onCallDispositionCancellation = "cancellation"

	onCallInventoryActive  = "Active"
	onCallInventoryRetired = "Retired"
)

// No link, provider status dump, or URL-derived fingerprint is stored here.
type onCallSelectionConfig struct {
	Type        string `json:"type"`
	ChannelMode string `json:"channelMode"`
	ChannelName string `json:"channelName,omitempty"`
	ChannelID   string `json:"channelID,omitempty"`
}

type onCallBinding struct {
	ID  string `json:"id,omitempty"`
	UID string `json:"uid,omitempty"`
}

type onCallConfiguration struct {
	Selection  onCallSelectionConfig    `json:"selection"`
	Responders []string                 `json:"responders"`
	ShiftStart string                   `json:"shiftStart"`
	Bindings   map[string]onCallBinding `json:"bindings"`
}

type onCallInventory struct {
	State              string        `json:"state"`
	Integration        onCallBinding `json:"integration"`
	Route              onCallBinding `json:"route"`
	RetiredTransaction string        `json:"retiredTransaction,omitempty"`
}

type onCallTransition struct {
	FromType                 string              `json:"fromType"`
	ToType                   string              `json:"toType"`
	Phase                    string              `json:"phase"`
	Disposition              string              `json:"disposition"`
	Generation               string              `json:"generation"`
	Fingerprint              string              `json:"fingerprint"`
	Source                   onCallConfiguration `json:"source"`
	Target                   onCallConfiguration `json:"target"`
	SourceIncomplete         bool                `json:"sourceIncomplete,omitempty"`
	SourceIntegrationPlanned bool                `json:"sourceIntegrationPlanned,omitempty"`
	SourceRoutePlanned       bool                `json:"sourceRoutePlanned,omitempty"`
	PlannedShared            []string            `json:"plannedShared,omitempty"`
	PlannedIntegration       bool                `json:"plannedIntegration"`
	PlannedRoute             bool                `json:"plannedRoute"`
	KeepType                 string              `json:"keepType,omitempty"`
	RetireType               string              `json:"retireType,omitempty"`
}

type onCallStableEdit struct {
	Configuration onCallConfiguration `json:"configuration"`
	Fingerprint   string              `json:"fingerprint"`
	PlannedUsers  []string            `json:"plannedUsers"`
}

type onCallJournal struct {
	ownerAPIVersion     string                     // Taken from the observed composite, never persisted in status.
	Version             string                     `json:"version"`
	OwnerUID            string                     `json:"ownerUID"`
	Name                string                     `json:"name"`
	Namespace           string                     `json:"namespace"`
	Stack               string                     `json:"stack"`
	ActiveType          string                     `json:"activeType"`
	ActiveConfiguration onCallConfiguration        `json:"activeConfiguration"`
	Inventory           map[string]onCallInventory `json:"inventory"`
	Transition          *onCallTransition          `json:"transition,omitempty"`
	StableEdit          *onCallStableEdit          `json:"stableEdit,omitempty"`
}

// onCallTransitionEvidence captures observed cluster facts for one reconcile
// turn of an active migration transition.
type onCallTransitionEvidence struct {
	ObservedPhase       string
	TargetIntegrationID string
	TargetSlackReady    bool
	TargetBarrierReady  bool
	SourceBarrierReady  bool
	KeepBarrierReady    bool
	RouteAbsent         bool
	IntegrationAbsent   bool
}

// onCallTransitionOutcome reports the pruning and completion directives implied
// by a single migration-journal state step.
type onCallTransitionOutcome struct {
	PruneRetireRoute       bool
	PruneRetireIntegration bool
	PruneRetireSlack       bool
	RetireType             string
	Completed              bool
}

func onCallValidIntegrationType(typ string) bool {
	return typ == onCallTypeInboundEmail || typ == onCallTypeGrafanaAlerting
}

func onCallCopyConfiguration(c onCallConfiguration) onCallConfiguration {
	result := c
	result.Responders = append([]string(nil), c.Responders...)
	result.Bindings = map[string]onCallBinding{}
	for key, b := range c.Bindings {
		result.Bindings[key] = b
	}
	return result
}

func onCallFingerprint(source, target onCallConfiguration) string {
	data, _ := json.Marshal([]onCallConfiguration{source, target})
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func onCallTransitionCommitted(phase string) bool {
	return phase == onCallPhaseRetiringRoute || phase == onCallPhaseRetiringIntegration
}

func onCallTransitionKeepConfig(tr *onCallTransition) onCallConfiguration {
	if tr.Disposition == onCallDispositionCancellation {
		return tr.Source
	}
	return tr.Target
}

func onCallRetirementAuthority(tr *onCallTransition) (string, string) {
	if tr.Disposition == onCallDispositionCancellation {
		return tr.FromType, tr.ToType
	}
	return tr.ToType, tr.FromType
}

func onCallValidateJournal(j *onCallJournal) error {
	if j == nil {
		return nil
	}
	if j.ActiveType != "" && !onCallValidIntegrationType(j.ActiveType) {
		return fmt.Errorf("OnCall journal active type is invalid")
	}
	for typ, entry := range j.Inventory {
		if !onCallValidIntegrationType(typ) || (entry.State != onCallInventoryActive && entry.State != onCallInventoryRetired) {
			return fmt.Errorf("OnCall journal inventory is invalid")
		}
	}
	if edit := j.StableEdit; edit != nil {
		if j.Transition != nil || edit.Configuration.Selection.Type != j.ActiveType || edit.Fingerprint != onCallFingerprint(j.ActiveConfiguration, edit.Configuration) {
			return fmt.Errorf("OnCall stable edit is invalid")
		}
	}
	if tr := j.Transition; tr != nil {
		switch tr.Phase {
		case onCallPhaseBuilding, onCallPhaseCancelling, onCallPhasePrepared, onCallPhaseRetiringRoute, onCallPhaseRetiringIntegration:
		default:
			return fmt.Errorf("OnCall journal phase is invalid")
		}
		if !onCallValidIntegrationType(tr.ToType) || (tr.FromType != "" && !onCallValidIntegrationType(tr.FromType)) || tr.ToType == tr.FromType || (tr.Disposition != onCallDispositionPromotion && tr.Disposition != onCallDispositionCancellation) || tr.Fingerprint != onCallFingerprint(tr.Source, tr.Target) {
			return fmt.Errorf("OnCall journal transaction is invalid")
		}
		if tr.Phase == onCallPhasePrepared || onCallTransitionCommitted(tr.Phase) {
			keep, lose := onCallRetirementAuthority(tr)
			if tr.KeepType != keep || tr.RetireType != lose || keep == "" {
				return fmt.Errorf("OnCall retirement authority is invalid")
			}
		}
	}
	return nil
}

func onCallDecodeJournal(xr map[string]any) (*onCallJournal, error) {
	status, _ := xr["status"].(map[string]any)
	raw, present := status["onCallIdentity"]
	if !present {
		return nil, nil
	}
	data, err := json.Marshal(raw)
	if err != nil {
		return nil, fmt.Errorf("OnCall journal is invalid")
	}
	j := &onCallJournal{}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if decoder.Decode(j) != nil {
		return nil, fmt.Errorf("OnCall journal is invalid")
	}
	meta, _ := xr["metadata"].(map[string]any)
	if j.Version != "v1" || j.OwnerUID == "" || j.OwnerUID != stringValue(meta, "uid", "") || j.Name != stringValue(meta, "name", "") || j.Namespace != stringValue(meta, "namespace", "") || j.Stack != accessStackReference(xr) || j.Inventory == nil {
		return nil, fmt.Errorf("OnCall journal ownership or binding mismatch")
	}
	if err := onCallValidateJournal(j); err != nil {
		return nil, err
	}
	j.ownerAPIVersion, _ = xr["apiVersion"].(string)
	return j, nil
}

// onCallBeginBootstrap initializes the first journal transition from either an
// existing active predecessor or an empty fresh installation. It returns true
// when the requested type already matches ActiveType and no identity migration
// is required.
func onCallBeginBootstrap(j *onCallJournal, source, target onCallConfiguration, generation string) bool {
	if j.ActiveType == target.Selection.Type {
		// No identity replacement is needed for a same-type Slack opt-in.
		j.ActiveConfiguration = target
		j.Transition = nil
		return true
	}
	j.Transition = &onCallTransition{
		FromType:           j.ActiveType,
		ToType:             target.Selection.Type,
		Phase:              onCallPhaseBuilding,
		Disposition:        onCallDispositionPromotion,
		Generation:         generation,
		Source:             source,
		Target:             target,
		PlannedIntegration: true,
		Fingerprint:        onCallFingerprint(source, target),
	}
	return false
}

// onCallBeginStableEdit persists a responder/selection edit plan without
// replacing active authority before all responder lookups are observed.
func onCallBeginStableEdit(j *onCallJournal, updated onCallConfiguration, plannedUsers []string) {
	old := j.ActiveConfiguration
	updated.Bindings = onCallCopyConfiguration(old).Bindings
	if updated.Selection != old.Selection {
		delete(updated.Bindings, string(onCallSlackKey(j.ActiveType)))
	}
	j.StableEdit = &onCallStableEdit{
		Configuration: updated,
		PlannedUsers:  plannedUsers,
		Fingerprint:   onCallFingerprint(old, updated),
	}
}

// onCallCommitStableEdit promotes a completed stable edit into active authority.
func onCallCommitStableEdit(j *onCallJournal) {
	j.ActiveConfiguration = j.StableEdit.Configuration
	j.StableEdit = nil
}

// onCallBeginMigration transitions a stable journal into Building for a new
// integration type, re-activating any retired inventory entry with its retained
// external IDs while refusing to reuse retired Kubernetes UIDs.
func onCallBeginMigration(j *onCallJournal, selection onCallSelectionConfig, generation string) {
	source := j.ActiveConfiguration
	target := onCallCopyConfiguration(source)
	target.Selection = selection
	if entry, exists := j.Inventory[selection.Type]; exists {
		entry.State = onCallInventoryActive
		entry.Integration.UID = ""
		entry.Route.UID = ""
		j.Inventory[selection.Type] = entry
	}
	j.Transition = &onCallTransition{
		FromType:           j.ActiveType,
		ToType:             selection.Type,
		Phase:              onCallPhaseBuilding,
		Disposition:        onCallDispositionPromotion,
		Generation:         generation,
		Source:             source,
		Target:             target,
		PlannedIntegration: true,
		Fingerprint:        onCallFingerprint(source, target),
	}
}

// onCallEvaluatePreCommitOptOut handles a user changing integrationType before
// the journal reaches a committed retirement phase. When reversing a source-free
// fresh staging transition, it installs a replacement promotion plan and returns
// true so the caller persists it before issuing the new type.
func onCallEvaluatePreCommitOptOut(j *onCallJournal, observedPhase string, selection onCallSelectionConfig) bool {
	tr := j.Transition
	if tr == nil || onCallTransitionCommitted(observedPhase) || tr.Disposition != onCallDispositionPromotion || selection.Type == tr.ToType {
		return false
	}
	if tr.FromType == "" {
		// Establish the requested type before retiring any potentially issued
		// fresh child. Persist this new plan without issuing it yet.
		old := onCallCopyConfiguration(tr.Target)
		replacement := onCallCopyConfiguration(old)
		replacement.Selection = selection
		j.Transition = &onCallTransition{
			FromType:                 tr.ToType,
			ToType:                   selection.Type,
			Phase:                    onCallPhaseBuilding,
			Disposition:              onCallDispositionPromotion,
			Generation:               tr.Generation,
			Source:                   old,
			Target:                   replacement,
			SourceIncomplete:         true,
			SourceIntegrationPlanned: tr.PlannedIntegration,
			SourceRoutePlanned:       tr.PlannedRoute,
			PlannedIntegration:       true,
			PlannedShared:            tr.PlannedShared,
			Fingerprint:              onCallFingerprint(old, replacement),
		}
		return true
	}
	tr.Disposition = onCallDispositionCancellation
	tr.Phase = onCallPhaseCancelling
	tr.KeepType = ""
	tr.RetireType = ""
	return false
}

// onCallAdvanceTransition executes one idempotent turn of the migration-journal
// state machine using only observed persisted phase authority and explicit
// readiness/absence evidence.
func onCallAdvanceTransition(j *onCallJournal, ev onCallTransitionEvidence) (onCallTransitionOutcome, error) {
	var outcome onCallTransitionOutcome
	tr := j.Transition
	if tr == nil {
		return outcome, nil
	}

	switch ev.ObservedPhase {
	case onCallPhaseBuilding:
		if tr.Phase == onCallPhaseBuilding {
			if ev.TargetIntegrationID != "" && !tr.PlannedRoute && ev.TargetSlackReady {
				tr.PlannedRoute = true
			} else if tr.PlannedRoute && ev.TargetBarrierReady {
				if tr.FromType == "" {
					j.ActiveType = tr.ToType
					j.ActiveConfiguration = tr.Target
					j.Transition = nil
					outcome.Completed = true
				} else {
					tr.Phase = onCallPhasePrepared
					tr.KeepType = tr.ToType
					tr.RetireType = tr.FromType
				}
			}
		}

	case onCallPhaseCancelling:
		if tr.Disposition == onCallDispositionCancellation && ev.SourceBarrierReady {
			tr.Phase = onCallPhasePrepared
			tr.KeepType = tr.FromType
			tr.RetireType = tr.ToType
		}

	case onCallPhasePrepared:
		if tr.Phase == onCallPhasePrepared {
			if !ev.KeepBarrierReady {
				return outcome, fmt.Errorf("OnCall keep pair is not current; preserving migration")
			}
			tr.Phase = onCallPhaseRetiringRoute
		}

	case onCallPhaseRetiringRoute:
		if !ev.KeepBarrierReady {
			return outcome, fmt.Errorf("OnCall committed keep pair is not current; preserving migration")
		}
		outcome.PruneRetireRoute = true
		outcome.RetireType = tr.RetireType
		if ev.RouteAbsent {
			tr.Phase = onCallPhaseRetiringIntegration
		}

	case onCallPhaseRetiringIntegration:
		if !ev.KeepBarrierReady {
			return outcome, fmt.Errorf("OnCall committed keep pair is not current; preserving migration")
		}
		outcome.PruneRetireRoute = true
		outcome.PruneRetireIntegration = true
		outcome.RetireType = tr.RetireType
		if ev.RouteAbsent && ev.IntegrationAbsent {
			tr.Fingerprint = onCallFingerprint(tr.Source, tr.Target)
			entry := j.Inventory[tr.RetireType]
			entry.State = onCallInventoryRetired
			entry.RetiredTransaction = tr.Fingerprint
			j.Inventory[tr.RetireType] = entry
			outcome.PruneRetireSlack = true
			outcome.Completed = true
			j.ActiveType = tr.KeepType
			j.ActiveConfiguration = onCallTransitionKeepConfig(tr)
			j.Transition = nil
		}
	}

	if j.Transition != nil {
		j.Transition.Fingerprint = onCallFingerprint(j.Transition.Source, j.Transition.Target)
	}
	return outcome, nil
}
