// Formal model of the OnCall migration-journal state machine
// (platform/function/oncallidentity_journal.go).
// Verifies two-turn observed authority, pre-commit rollback, post-commit
// opt-out immunity, route-before-integration retirement with named absence
// witnesses, external ID retention for reverse adoption, and idempotency.
module oncallidentity_journal {
  pure val NONE = "none"
  pure val EMAIL = "inbound_email"
  pure val ALERTING = "grafana_alerting"
  pure val TYPES = Set(EMAIL, ALERTING)

  type InvEntry = { state: str, extID: int, intUID: int, routeUID: int }
  type Journal = {
    activeType: str, phase: str, disposition: str, fromType: str, toType: str,
    keepType: str, retireType: str, plannedRoute: bool,
    inv: str -> InvEntry, retiredUIDs: Set[int],
  }
  type World = {
    desiredType: str, admitted: bool,
    intExists: str -> bool, routeExists: str -> bool,
    intCurrent: str -> bool, routeCurrent: str -> bool,
    routeAbsentWitness: str -> bool, intAbsentWitness: str -> bool, uidSeq: int,
  }
  type Audit = {
    observedPhase: str, prevPhase: str, prevCommitted: bool,
    prevDisposition: str, prevKeepType: str, prevRetireType: str,
    prevExtID: str -> int, lastAdmitted: bool, prunedRoute: str, prunedInt: str,
  }

  var journal: Journal
  var world: World
  var audit: Audit

  pure def committed(p: str): bool = p == "RetiringRoute" or p == "RetiringIntegration"
  pure def extIDFor(t: str): int = if (t == EMAIL) 1 else 2
  pure def keepConfigType(j: Journal): str = if (j.disposition == "cancellation") j.fromType else j.toType

  def barrierReady(t: str): bool =
    t != NONE and world.intExists.get(t) and world.routeExists.get(t) and
    world.intCurrent.get(t) and world.routeCurrent.get(t)

  def snapAudit(adm: bool, pRoute: str, pInt: str): Audit = {
    observedPhase: journal.phase, prevPhase: journal.phase,
    prevCommitted: committed(journal.phase), prevDisposition: journal.disposition,
    prevKeepType: journal.keepType, prevRetireType: journal.retireType,
    prevExtID: Map(EMAIL -> journal.inv.get(EMAIL).extID, ALERTING -> journal.inv.get(ALERTING).extID),
    lastAdmitted: adm, prunedRoute: pRoute, prunedInt: pInt,
  }

  def nextJournalAndPrune: { j: Journal, pRoute: str, pInt: str } = {
    val obs = journal.phase
    if (not(world.admitted)) { j: journal, pRoute: NONE, pInt: NONE }
    else if (obs == "Stable") {
      if (world.desiredType == journal.activeType) { j: journal, pRoute: NONE, pInt: NONE }
      else {
        val prev = journal.inv.get(world.desiredType)
        val react = if (prev.state == "Retired") { ...prev, state: "Active", intUID: 0, routeUID: 0 }
                    else { ...prev, state: "Active" }
        { j: { ...journal, phase: "Building", disposition: "promotion",
               fromType: journal.activeType, toType: world.desiredType,
               keepType: NONE, retireType: NONE, plannedRoute: false,
               inv: journal.inv.set(world.desiredType, react) }, pRoute: NONE, pInt: NONE }
      }
    } else {
      val optOut = not(committed(obs)) and journal.disposition == "promotion" and world.desiredType != journal.toType
      val j0 = if (optOut) { ...journal, disposition: "cancellation", phase: "Cancelling", keepType: NONE, retireType: NONE }
               else journal
      val keepT = keepConfigType(j0)
      if (obs == "Building") {
        if (j0.phase != "Building") { j: j0, pRoute: NONE, pInt: NONE }
        else if (not(j0.plannedRoute) and j0.inv.get(j0.toType).extID != 0)
          { j: { ...j0, plannedRoute: true }, pRoute: NONE, pInt: NONE }
        else if (j0.plannedRoute and barrierReady(j0.toType))
          { j: { ...j0, phase: "Prepared", keepType: j0.toType, retireType: j0.fromType }, pRoute: NONE, pInt: NONE }
        else { j: j0, pRoute: NONE, pInt: NONE }
      } else if (obs == "Cancelling") {
        if (j0.disposition == "cancellation" and barrierReady(j0.fromType))
          { j: { ...j0, phase: "Prepared", keepType: j0.fromType, retireType: j0.toType }, pRoute: NONE, pInt: NONE }
        else { j: j0, pRoute: NONE, pInt: NONE }
      } else if (obs == "Prepared") {
        if (j0.phase != "Prepared" or not(barrierReady(keepT))) { j: j0, pRoute: NONE, pInt: NONE }
        else { j: { ...j0, phase: "RetiringRoute" }, pRoute: NONE, pInt: NONE }
      } else if (obs == "RetiringRoute") {
        if (not(barrierReady(keepT))) { j: j0, pRoute: NONE, pInt: NONE }
        else if (not(world.routeExists.get(j0.retireType)) and world.routeAbsentWitness.get(j0.retireType))
          { j: { ...j0, phase: "RetiringIntegration" }, pRoute: j0.retireType, pInt: NONE }
        else { j: j0, pRoute: j0.retireType, pInt: NONE }
      } else {
        if (not(barrierReady(keepT))) { j: j0, pRoute: NONE, pInt: NONE }
        else if (not(world.routeExists.get(j0.retireType)) and world.routeAbsentWitness.get(j0.retireType) and
                 not(world.intExists.get(j0.retireType)) and world.intAbsentWitness.get(j0.retireType)) {
          val old = j0.inv.get(j0.retireType)
          { j: { ...j0, activeType: j0.keepType, phase: "Stable", disposition: NONE,
                 fromType: NONE, toType: NONE, keepType: NONE, retireType: NONE, plannedRoute: false,
                 inv: j0.inv.set(j0.retireType, { ...old, state: "Retired" }),
                 retiredUIDs: j0.retiredUIDs.union(Set(old.intUID, old.routeUID).exclude(Set(0))) },
            pRoute: j0.retireType, pInt: j0.retireType }
        } else { j: j0, pRoute: j0.retireType, pInt: j0.retireType }
      }
    }
  }

  action init = all {
    journal' = {
      activeType: EMAIL, phase: "Stable", disposition: NONE,
      fromType: NONE, toType: NONE, keepType: NONE, retireType: NONE, plannedRoute: false,
      inv: Map(EMAIL -> { state: "Active", extID: 1, intUID: 1, routeUID: 2 },
               ALERTING -> { state: "Absent", extID: 0, intUID: 0, routeUID: 0 }),
      retiredUIDs: Set(),
    },
    world' = {
      desiredType: EMAIL, admitted: true, uidSeq: 3,
      intExists: Map(EMAIL -> true, ALERTING -> false), routeExists: Map(EMAIL -> true, ALERTING -> false),
      intCurrent: Map(EMAIL -> true, ALERTING -> false), routeCurrent: Map(EMAIL -> true, ALERTING -> false),
      routeAbsentWitness: Map(EMAIL -> false, ALERTING -> true), intAbsentWitness: Map(EMAIL -> false, ALERTING -> true),
    },
    audit' = {
      observedPhase: "Stable", prevPhase: "Stable", prevCommitted: false,
      prevDisposition: NONE, prevKeepType: NONE, prevRetireType: NONE,
      prevExtID: Map(EMAIL -> 1, ALERTING -> 0), lastAdmitted: true, prunedRoute: NONE, prunedInt: NONE,
    },
  }

  action reconcile = {
    val res = nextJournalAndPrune
    all {
      journal' = res.j,
      world' = {
        ...world,
        routeExists: if (res.pRoute != NONE) world.routeExists.set(res.pRoute, false) else world.routeExists,
        routeCurrent: if (res.pRoute != NONE) world.routeCurrent.set(res.pRoute, false) else world.routeCurrent,
        intExists: if (res.pInt != NONE) world.intExists.set(res.pInt, false) else world.intExists,
        intCurrent: if (res.pInt != NONE) world.intCurrent.set(res.pInt, false) else world.intCurrent,
      },
      audit' = snapAudit(world.admitted, res.pRoute, res.pInt),
    }
  }

  action flipDesired(t: str): bool = all {
    t != world.desiredType, world' = { ...world, desiredType: t },
    journal' = journal, audit' = snapAudit(world.admitted, NONE, NONE),
  }

  action toggleAdmission = all {
    world' = { ...world, admitted: not(world.admitted) },
    journal' = journal, audit' = snapAudit(not(world.admitted), NONE, NONE),
  }

  action observeTargetIntegration = all {
    journal.phase == "Building", not(world.intExists.get(journal.toType)),
    val t = journal.toType
    val e = journal.inv.get(t)
    val id = if (e.extID != 0) e.extID else extIDFor(t)
    all {
      journal' = { ...journal, inv: journal.inv.set(t, { ...e, state: "Active", extID: id, intUID: world.uidSeq }) },
      world' = { ...world, intExists: world.intExists.set(t, true), intCurrent: world.intCurrent.set(t, true),
                 intAbsentWitness: world.intAbsentWitness.set(t, false), uidSeq: world.uidSeq + 1 },
      audit' = snapAudit(world.admitted, NONE, NONE),
    }
  }

  action observeTargetRoute = all {
    journal.phase == "Building", journal.plannedRoute, not(world.routeExists.get(journal.toType)),
    val t = journal.toType
    val e = journal.inv.get(t)
    all {
      journal' = { ...journal, inv: journal.inv.set(t, { ...e, routeUID: world.uidSeq }) },
      world' = { ...world, routeExists: world.routeExists.set(t, true), routeCurrent: world.routeCurrent.set(t, true),
                 routeAbsentWitness: world.routeAbsentWitness.set(t, false), uidSeq: world.uidSeq + 1 },
      audit' = snapAudit(world.admitted, NONE, NONE),
    }
  }

  action resolveAbsenceWitness(t: str): bool = all {
    not(world.routeExists.get(t)) or not(world.intExists.get(t)),
    world' = {
      ...world,
      routeAbsentWitness: if (not(world.routeExists.get(t))) world.routeAbsentWitness.set(t, true) else world.routeAbsentWitness,
      intAbsentWitness: if (not(world.intExists.get(t))) world.intAbsentWitness.set(t, true) else world.intAbsentWitness,
    },
    journal' = journal, audit' = snapAudit(world.admitted, NONE, NONE),
  }

  action step = any {
    reconcile, toggleAdmission, observeTargetIntegration, observeTargetRoute,
    nondet t = TYPES.oneOf() flipDesired(t),
    nondet t = TYPES.oneOf() resolveAbsenceWitness(t),
  }

  val invJournalAuthorityValid =
    if (journal.phase == "Stable") journal.disposition == NONE and journal.keepType == NONE and journal.retireType == NONE
    else if (journal.phase == "Building" or journal.phase == "Cancelling") journal.keepType == NONE and journal.retireType == NONE
    else {
      val wantKeep = if (journal.disposition == "cancellation") journal.fromType else journal.toType
      val wantRetire = if (journal.disposition == "cancellation") journal.toType else journal.fromType
      journal.keepType == wantKeep and journal.retireType == wantRetire and journal.keepType != NONE and journal.keepType != journal.retireType
    }
  val invKeepPairAlwaysPresent =
    (audit.prunedRoute == NONE and audit.prunedInt == NONE) or
    barrierReady(if (journal.phase == "Stable") journal.activeType else journal.keepType)
  val invNoSameTurnWithdrawal =
    (audit.prunedRoute == NONE or committed(audit.observedPhase)) and
    (audit.prunedInt == NONE or audit.observedPhase == "RetiringIntegration")
  val invRouteBeforeIntegrationRetirement =
    audit.prunedInt == NONE or (not(world.routeExists.get(audit.prunedInt)) and world.routeAbsentWitness.get(audit.prunedInt))
  val invCommittedNoRollback =
    not(audit.prevCommitted) or journal.phase == "Stable" or
    (journal.disposition == audit.prevDisposition and journal.keepType == audit.prevKeepType and journal.retireType == audit.prevRetireType)
  val invRetainedExternalIDsAndFreshUIDs = TYPES.forall(t =>
    (audit.prevExtID.get(t) == 0 or journal.inv.get(t).extID == audit.prevExtID.get(t)) and
    (journal.inv.get(t).state != "Active" or
      (not(journal.inv.get(t).intUID.in(journal.retiredUIDs)) and not(journal.inv.get(t).routeUID.in(journal.retiredUIDs)))))
  val invClosedAdmissionPreservesState =
    audit.lastAdmitted or (journal.phase == audit.prevPhase and audit.prunedRoute == NONE and audit.prunedInt == NONE)

  val safetyInvariants =
    invJournalAuthorityValid and invKeepPairAlwaysPresent and invNoSameTurnWithdrawal and
    invRouteBeforeIntegrationRetirement and invCommittedNoRollback and
    invRetainedExternalIDsAndFreshUIDs and invClosedAdmissionPreservesState

  run rollbackFromPreparedTest = init.then(flipDesired(ALERTING)).then(reconcile)
    .then(observeTargetIntegration).then(reconcile).then(observeTargetRoute).then(reconcile)
    .then(all { assert(journal.phase == "Prepared" and safetyInvariants), flipDesired(EMAIL) })
    .then(reconcile).then(all { assert(journal.phase == "Cancelling" and safetyInvariants), reconcile })
    .then(all { assert(journal.phase == "Prepared" and journal.keepType == EMAIL and safetyInvariants), reconcile })
    .then(all { assert(journal.phase == "RetiringRoute" and audit.prunedRoute == NONE and safetyInvariants), reconcile })
    .then(resolveAbsenceWitness(ALERTING)).then(reconcile)
    .then(all { assert(journal.phase == "RetiringIntegration" and audit.prunedInt == NONE and safetyInvariants), reconcile })
    .then(resolveAbsenceWitness(ALERTING)).then(reconcile)
    .then(all { assert(journal.phase == "Stable" and journal.activeType == EMAIL and safetyInvariants), reconcile })

  run committedOptOutAndReverseAdoptionTest = init.then(flipDesired(ALERTING)).then(reconcile)
    .then(observeTargetIntegration).then(reconcile).then(observeTargetRoute).then(reconcile)
    .then(reconcile).then(flipDesired(EMAIL)).then(reconcile)
    .then(all { assert(journal.phase == "RetiringRoute" and journal.disposition == "promotion" and safetyInvariants), resolveAbsenceWitness(EMAIL) })
    .then(reconcile).then(reconcile).then(resolveAbsenceWitness(EMAIL)).then(reconcile)
    .then(all { assert(journal.phase == "Stable" and journal.activeType == ALERTING and journal.inv.get(EMAIL).extID == 1 and safetyInvariants), reconcile })
    .then(all { assert(journal.phase == "Building" and journal.toType == EMAIL and journal.inv.get(EMAIL).extID == 1 and journal.inv.get(EMAIL).intUID == 0 and safetyInvariants), observeTargetIntegration })
    .then(all { assert(journal.inv.get(EMAIL).extID == 1 and not(journal.inv.get(EMAIL).intUID.in(journal.retiredUIDs)) and safetyInvariants), reconcile })

  run idempotentStutterAndUnresolvedAbsenceTest = init.then(flipDesired(ALERTING)).then(reconcile)
    .then(reconcile).then(all { assert(journal.phase == "Building" and not(journal.plannedRoute) and safetyInvariants), observeTargetIntegration })
    .then(reconcile).then(observeTargetRoute).then(reconcile).then(reconcile).then(reconcile)
    .then(reconcile).then(all { assert(journal.phase == "RetiringRoute" and audit.prunedInt == NONE and safetyInvariants), reconcile })
}
