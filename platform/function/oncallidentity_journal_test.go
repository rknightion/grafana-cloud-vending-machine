package main

import (
	"encoding/json"
	"testing"
)

func testOnCallJournalFixture(activeType string) *onCallJournal {
	cfg := onCallConfiguration{
		Selection:  onCallSelectionConfig{Type: activeType, ChannelMode: "none"},
		Responders: []string{"responder-a"},
		ShiftStart: "2020-01-06T00:00:00",
		Bindings:   map[string]onCallBinding{"escalation-chain": {ID: "chain-1", UID: "uid-chain-1"}},
	}
	inventory := map[string]onCallInventory{}
	if activeType != "" {
		inventory[activeType] = onCallInventory{
			State:       onCallInventoryActive,
			Integration: onCallBinding{ID: "ext-int-" + activeType, UID: "uid-int-" + activeType},
			Route:       onCallBinding{ID: "ext-route-" + activeType, UID: "uid-route-" + activeType},
		}
	}
	return &onCallJournal{
		Version:             "v1",
		OwnerUID:            "owner-fixture",
		Name:                "stackdemo",
		Namespace:           "grafana-vending",
		Stack:               "stackdemo",
		ActiveType:          activeType,
		ActiveConfiguration: cfg,
		Inventory:           inventory,
	}
}

func assertJournalValid(t *testing.T, j *onCallJournal) {
	t.Helper()
	if err := onCallValidateJournal(j); err != nil {
		t.Fatalf("journal failed validation: %v", err)
	}
}

func journalJSON(t *testing.T, j *onCallJournal) string {
	t.Helper()
	data, err := json.Marshal(j)
	if err != nil {
		t.Fatalf("marshal journal: %v", err)
	}
	return string(data)
}

func TestOnCallIdentityJournalForwardAndReverseLifecycle(t *testing.T) {
	j := testOnCallJournalFixture(onCallTypeInboundEmail)
	targetSel := onCallSelectionConfig{Type: onCallTypeGrafanaAlerting, ChannelMode: "none"}
	onCallBeginMigration(j, targetSel, "2")
	assertJournalValid(t, j)

	if j.Transition == nil || j.Transition.Phase != onCallPhaseBuilding || j.Transition.PlannedRoute {
		t.Fatalf("unexpected initial transition: %+v", j.Transition)
	}

	// Step 1: Integration ID observed -> plan route, stay Building (no prune).
	j.Inventory[onCallTypeGrafanaAlerting] = onCallInventory{
		State:       onCallInventoryActive,
		Integration: onCallBinding{ID: "ext-int-ga", UID: "uid-int-ga-1"},
	}
	out, err := onCallAdvanceTransition(j, onCallTransitionEvidence{
		ObservedPhase:       onCallPhaseBuilding,
		TargetIntegrationID: "ext-int-ga",
		TargetSlackReady:    true,
	})
	if err != nil || out.PruneRetireRoute || out.PruneRetireIntegration || !j.Transition.PlannedRoute || j.Transition.Phase != onCallPhaseBuilding {
		t.Fatalf("plan route step unexpected: err=%v out=%+v tr=%+v", err, out, j.Transition)
	}
	assertJournalValid(t, j)

	// Step 2: Target barrier ready -> Prepared (must NOT advance to RetiringRoute in same turn).
	j.Inventory[onCallTypeGrafanaAlerting] = onCallInventory{
		State:       onCallInventoryActive,
		Integration: onCallBinding{ID: "ext-int-ga", UID: "uid-int-ga-1"},
		Route:       onCallBinding{ID: "ext-route-ga", UID: "uid-route-ga-1"},
	}
	out, err = onCallAdvanceTransition(j, onCallTransitionEvidence{
		ObservedPhase:       onCallPhaseBuilding,
		TargetIntegrationID: "ext-int-ga",
		TargetSlackReady:    true,
		TargetBarrierReady:  true,
	})
	if err != nil || out.PruneRetireRoute || out.PruneRetireIntegration || j.Transition.Phase != onCallPhasePrepared || j.Transition.KeepType != onCallTypeGrafanaAlerting || j.Transition.RetireType != onCallTypeInboundEmail {
		t.Fatalf("prepared step unexpected: err=%v out=%+v tr=%+v", err, out, j.Transition)
	}
	assertJournalValid(t, j)

	// Step 3: Prepared -> RetiringRoute (must NOT prune route in same turn).
	out, err = onCallAdvanceTransition(j, onCallTransitionEvidence{
		ObservedPhase:    onCallPhasePrepared,
		KeepBarrierReady: true,
	})
	if err != nil || out.PruneRetireRoute || out.PruneRetireIntegration || j.Transition.Phase != onCallPhaseRetiringRoute {
		t.Fatalf("prepared->retiring-route unexpected: err=%v out=%+v tr=%+v", err, out, j.Transition)
	}
	assertJournalValid(t, j)

	// Step 4: RetiringRoute without named route-absence witness -> prune route, stay RetiringRoute.
	out, err = onCallAdvanceTransition(j, onCallTransitionEvidence{
		ObservedPhase:    onCallPhaseRetiringRoute,
		KeepBarrierReady: true,
		RouteAbsent:      false,
	})
	if err != nil || !out.PruneRetireRoute || out.PruneRetireIntegration || j.Transition.Phase != onCallPhaseRetiringRoute {
		t.Fatalf("retiring-route wait unexpected: err=%v out=%+v tr=%+v", err, out, j.Transition)
	}
	assertJournalValid(t, j)

	// Step 5: RetiringRoute with named route-absence witness -> advance to RetiringIntegration, still NO integration prune this turn.
	out, err = onCallAdvanceTransition(j, onCallTransitionEvidence{
		ObservedPhase:    onCallPhaseRetiringRoute,
		KeepBarrierReady: true,
		RouteAbsent:      true,
	})
	if err != nil || !out.PruneRetireRoute || out.PruneRetireIntegration || j.Transition.Phase != onCallPhaseRetiringIntegration {
		t.Fatalf("retiring-route->retiring-integration unexpected: err=%v out=%+v tr=%+v", err, out, j.Transition)
	}
	assertJournalValid(t, j)

	// Step 6: RetiringIntegration without integration absence witness -> prune both, stay RetiringIntegration.
	out, err = onCallAdvanceTransition(j, onCallTransitionEvidence{
		ObservedPhase:     onCallPhaseRetiringIntegration,
		KeepBarrierReady:  true,
		RouteAbsent:       true,
		IntegrationAbsent: false,
	})
	if err != nil || !out.PruneRetireRoute || !out.PruneRetireIntegration || out.Completed || j.Transition == nil || j.Transition.Phase != onCallPhaseRetiringIntegration {
		t.Fatalf("retiring-integration wait unexpected: err=%v out=%+v tr=%+v", err, out, j.Transition)
	}
	assertJournalValid(t, j)

	// Step 7: RetiringIntegration with both witnesses -> complete, retire predecessor preserving external IDs.
	out, err = onCallAdvanceTransition(j, onCallTransitionEvidence{
		ObservedPhase:     onCallPhaseRetiringIntegration,
		KeepBarrierReady:  true,
		RouteAbsent:       true,
		IntegrationAbsent: true,
	})
	if err != nil || !out.Completed || !out.PruneRetireSlack || j.Transition != nil || j.ActiveType != onCallTypeGrafanaAlerting {
		t.Fatalf("completion step unexpected: err=%v out=%+v journal=%+v", err, out, j)
	}
	assertJournalValid(t, j)

	retired := j.Inventory[onCallTypeInboundEmail]
	if retired.State != onCallInventoryRetired || retired.Integration.ID != "ext-int-inbound_email" || retired.Route.ID != "ext-route-inbound_email" {
		t.Fatalf("retired predecessor lost external IDs: %+v", retired)
	}

	// Reverse migration: re-activates retired entry, preserves external IDs, clears retired Kubernetes UIDs.
	onCallBeginMigration(j, onCallSelectionConfig{Type: onCallTypeInboundEmail, ChannelMode: "none"}, "3")
	assertJournalValid(t, j)
	reactivated := j.Inventory[onCallTypeInboundEmail]
	if reactivated.State != onCallInventoryActive || reactivated.Integration.ID != "ext-int-inbound_email" || reactivated.Route.ID != "ext-route-inbound_email" || reactivated.Integration.UID != "" || reactivated.Route.UID != "" {
		t.Fatalf("reverse migration failed to preserve external IDs or clear retired UIDs: %+v", reactivated)
	}
}

func TestOnCallIdentityJournalPreCommitRollbackFromPreparedPreservesAuthority(t *testing.T) {
	j := testOnCallJournalFixture(onCallTypeInboundEmail)
	onCallBeginMigration(j, onCallSelectionConfig{Type: onCallTypeGrafanaAlerting, ChannelMode: "none"}, "2")
	j.Transition.PlannedRoute = true
	_, err := onCallAdvanceTransition(j, onCallTransitionEvidence{
		ObservedPhase:       onCallPhaseBuilding,
		TargetIntegrationID: "ext-int-ga",
		TargetSlackReady:    true,
		TargetBarrierReady:  true,
	})
	if err != nil || j.Transition.Phase != onCallPhasePrepared {
		t.Fatalf("setup Prepared failed: err=%v tr=%+v", err, j.Transition)
	}

	// User opts back to inbound_email while observed phase is Prepared (not yet committed).
	observedPhase := j.Transition.Phase
	replaced := onCallEvaluatePreCommitOptOut(j, observedPhase, onCallSelectionConfig{Type: onCallTypeInboundEmail, ChannelMode: "none"})
	if replaced {
		t.Fatal("existing-predecessor rollback must not take the fresh replacement path")
	}
	if j.Transition.Disposition != onCallDispositionCancellation || j.Transition.Phase != onCallPhaseCancelling || j.Transition.KeepType != "" || j.Transition.RetireType != "" {
		t.Fatalf("pre-commit opt-out from Prepared left invalid cancellation state: %+v", j.Transition)
	}
	assertJournalValid(t, j)

	// Advancing the same turn (observedPhase == Prepared) must keep Cancelling and must NOT jump to RetiringRoute.
	out, err := onCallAdvanceTransition(j, onCallTransitionEvidence{
		ObservedPhase:    observedPhase,
		KeepBarrierReady: true,
	})
	if err != nil || out.PruneRetireRoute || out.PruneRetireIntegration || j.Transition.Phase != onCallPhaseCancelling {
		t.Fatalf("same-turn Prepared step corrupted cancellation: err=%v out=%+v tr=%+v", err, out, j.Transition)
	}
	assertJournalValid(t, j)

	// Next turn observes Cancelling -> establishes cancellation authority (keep=inbound_email, retire=grafana_alerting).
	out, err = onCallAdvanceTransition(j, onCallTransitionEvidence{
		ObservedPhase:      onCallPhaseCancelling,
		SourceBarrierReady: true,
	})
	if err != nil || out.PruneRetireRoute || j.Transition.Phase != onCallPhasePrepared || j.Transition.KeepType != onCallTypeInboundEmail || j.Transition.RetireType != onCallTypeGrafanaAlerting {
		t.Fatalf("Cancelling->Prepared failed: err=%v out=%+v tr=%+v", err, out, j.Transition)
	}
	assertJournalValid(t, j)
}

func TestOnCallIdentityJournalCommittedOptOutAndBarrierFailClosed(t *testing.T) {
	for _, committedPhase := range []string{onCallPhaseRetiringRoute, onCallPhaseRetiringIntegration} {
		t.Run(committedPhase, func(t *testing.T) {
			j := testOnCallJournalFixture(onCallTypeInboundEmail)
			onCallBeginMigration(j, onCallSelectionConfig{Type: onCallTypeGrafanaAlerting, ChannelMode: "none"}, "2")
			j.Transition.Phase = committedPhase
			j.Transition.KeepType = onCallTypeGrafanaAlerting
			j.Transition.RetireType = onCallTypeInboundEmail
			assertJournalValid(t, j)

			// Committed phase must ignore user opt-out back to inbound_email.
			replaced := onCallEvaluatePreCommitOptOut(j, committedPhase, onCallSelectionConfig{Type: onCallTypeInboundEmail, ChannelMode: "none"})
			if replaced || j.Transition.Disposition != onCallDispositionPromotion || j.Transition.Phase != committedPhase || j.Transition.KeepType != onCallTypeGrafanaAlerting || j.Transition.RetireType != onCallTypeInboundEmail {
				t.Fatalf("committed phase %s allowed rollback mutation: replaced=%v tr=%+v", committedPhase, replaced, j.Transition)
			}

			// Missing keep barrier must fail closed with zero pruning and unchanged journal.
			before := journalJSON(t, j)
			out, err := onCallAdvanceTransition(j, onCallTransitionEvidence{
				ObservedPhase:     committedPhase,
				KeepBarrierReady:  false,
				RouteAbsent:       true,
				IntegrationAbsent: true,
			})
			if err == nil || out.PruneRetireRoute || out.PruneRetireIntegration || journalJSON(t, j) != before {
				t.Fatalf("committed phase %s did not fail closed on keep barrier loss: err=%v out=%+v", committedPhase, err, out)
			}
		})
	}
}

func TestOnCallIdentityJournalIdempotentStutterAndFreshOptOut(t *testing.T) {
	// Stuttering on non-advancing evidence is idempotent across every phase.
	j := testOnCallJournalFixture(onCallTypeInboundEmail)
	onCallBeginMigration(j, onCallSelectionConfig{Type: onCallTypeGrafanaAlerting, ChannelMode: "none"}, "2")
	for _, tc := range []struct {
		name  string
		setup func()
		ev    onCallTransitionEvidence
	}{
		{
			name:  "Building awaiting integration ID",
			setup: func() {},
			ev:    onCallTransitionEvidence{ObservedPhase: onCallPhaseBuilding, TargetSlackReady: true},
		},
		{
			name: "Cancelling awaiting source barrier",
			setup: func() {
				onCallEvaluatePreCommitOptOut(j, onCallPhaseBuilding, onCallSelectionConfig{Type: onCallTypeInboundEmail, ChannelMode: "none"})
			},
			ev: onCallTransitionEvidence{ObservedPhase: onCallPhaseCancelling, SourceBarrierReady: false},
		},
		{
			name: "RetiringRoute awaiting named absence",
			setup: func() {
				j.Transition.Disposition = onCallDispositionPromotion
				j.Transition.Phase = onCallPhaseRetiringRoute
				j.Transition.KeepType = onCallTypeGrafanaAlerting
				j.Transition.RetireType = onCallTypeInboundEmail
			},
			ev: onCallTransitionEvidence{ObservedPhase: onCallPhaseRetiringRoute, KeepBarrierReady: true, RouteAbsent: false},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.setup()
			assertJournalValid(t, j)
			firstOut, err := onCallAdvanceTransition(j, tc.ev)
			if err != nil {
				t.Fatalf("first advance failed: %v", err)
			}
			firstSnapshot := journalJSON(t, j)
			secondOut, err := onCallAdvanceTransition(j, tc.ev)
			if err != nil {
				t.Fatalf("second advance failed: %v", err)
			}
			if secondOut != firstOut || journalJSON(t, j) != firstSnapshot {
				t.Fatalf("stutter was not idempotent: out1=%+v out2=%+v", firstOut, secondOut)
			}
			assertJournalValid(t, j)
		})
	}

	// Fresh source-free opt-out installs a valid SourceIncomplete promotion plan.
	fresh := testOnCallJournalFixture("")
	sourceCfg := fresh.ActiveConfiguration
	targetCfg := onCallCopyConfiguration(sourceCfg)
	targetCfg.Selection = onCallSelectionConfig{Type: onCallTypeGrafanaAlerting, ChannelMode: "none"}
	if same := onCallBeginBootstrap(fresh, sourceCfg, targetCfg, "1"); same {
		t.Fatal("fresh bootstrap unexpectedly reported same-type")
	}
	assertJournalValid(t, fresh)
	replaced := onCallEvaluatePreCommitOptOut(fresh, onCallPhaseBuilding, onCallSelectionConfig{Type: onCallTypeInboundEmail, ChannelMode: "none"})
	if !replaced || !fresh.Transition.SourceIncomplete || !fresh.Transition.SourceIntegrationPlanned || fresh.Transition.SourceRoutePlanned || fresh.Transition.FromType != onCallTypeGrafanaAlerting || fresh.Transition.ToType != onCallTypeInboundEmail {
		t.Fatalf("fresh source-free opt-out unexpected: replaced=%v tr=%+v", replaced, fresh.Transition)
	}
	assertJournalValid(t, fresh)
}
