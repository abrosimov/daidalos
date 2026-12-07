<!-- Thank you for filing a report! Please ensure you have filled out all -->
<!-- sections, as it help us to address the problem effectively. -->

<!-- NOTE: Please try to ensure the bug can be produced on the latest release of -->
<!-- Apalache. See https://github.com/apalache-mc/apalache/releases -->

## Impact

<!-- Whether this is blocking your work or whether you are able to proceed using -->
<!-- workarounds or alternative approaches. -->

## Input specification

```
---- MODULE ApaUnsupported ----
\* Two invariants Apalache cannot evaluate: one uses ENABLED, which Apalache
\* does not support, the other filters an infinite set.
EXTENDS Integers

VARIABLE
    \* @type: Int;
    x

Init == x = 0

Next == x < 2 /\ x' = x + 1

CanStep == ENABLED Next

ChosenAboveTwo == x /= CHOOSE n \in Nat : n > 2

====
````

## The command line parameters used to run the tool

```
--config-file=/opt/daidalos/apalache-empty-config.json --out-dir=/work/.build/apalache-out --inv=ChosenAboveTwo --length=1
```

## Expected behavior

<!-- What did you expect to see? -->

## Log files

<details>

```
2026-12-07T20:09:00,308 [main] INFO  a.f.a.t.Tool\$ - # APALACHE version: 0.63.0 | build: 67b8ec6
2026-12-07T20:09:00,316 [main] INFO  a.f.a.t.t.o.CheckCmd - Tuning: 
2026-12-07T20:09:00,535 [main] INFO  a.f.a.i.p.PassChainExecutor - PASS #0: SanyParser
2026-12-07T20:09:00,769 [main] DEBUG a.f.a.i.p.PassChainExecutor - PASS #0: SanyParser [OK]
2026-12-07T20:09:00,770 [main] INFO  a.f.a.i.p.PassChainExecutor - PASS #1: TypeCheckerSnowcat
2026-12-07T20:09:00,771 [main] INFO  a.f.a.t.p.t.EtcTypeCheckerPassImpl -  > Running Snowcat .::.
2026-12-07T20:09:00,979 [main] INFO  a.f.a.t.p.t.EtcTypeCheckerPassImpl -  > Your types are purrfect!
2026-12-07T20:09:00,980 [main] INFO  a.f.a.t.p.t.EtcTypeCheckerPassImpl -  > All expressions are typed
2026-12-07T20:09:00,980 [main] DEBUG a.f.a.i.p.PassChainExecutor - PASS #1: TypeCheckerSnowcat [OK]
2026-12-07T20:09:00,980 [main] INFO  a.f.a.i.p.PassChainExecutor - PASS #2: ConfigurationPass
2026-12-07T20:09:00,983 [main] INFO  a.f.a.t.p.p.ConfigurationPassImpl -   > Set the initialization predicate to Init
2026-12-07T20:09:00,984 [main] INFO  a.f.a.t.p.p.ConfigurationPassImpl -   > Set the transition predicate to Next
2026-12-07T20:09:00,985 [main] INFO  a.f.a.t.p.p.ConfigurationPassImpl -   > Set an invariant to ChosenAboveTwo
2026-12-07T20:09:00,989 [main] DEBUG a.f.a.i.p.PassChainExecutor - PASS #2: ConfigurationPass [OK]
2026-12-07T20:09:00,989 [main] INFO  a.f.a.i.p.PassChainExecutor - PASS #3: DesugarerPass
2026-12-07T20:09:00,989 [main] INFO  a.f.a.t.p.p.DesugarerPassImpl -   > Desugaring...
2026-12-07T20:09:00,995 [main] DEBUG a.f.a.i.p.PassChainExecutor - PASS #3: DesugarerPass [OK]
2026-12-07T20:09:00,995 [main] INFO  a.f.a.i.p.PassChainExecutor - PASS #4: InlinePass
2026-12-07T20:09:00,996 [main] INFO  a.f.a.t.p.p.InlinePassImpl - Leaving only relevant operators: CInitPrimed, ChosenAboveTwo, Init, InitPrimed, Next
2026-12-07T20:09:01,029 [main] DEBUG a.f.a.i.p.PassChainExecutor - PASS #4: InlinePass [OK]
2026-12-07T20:09:01,029 [main] INFO  a.f.a.i.p.PassChainExecutor - PASS #5: TemporalPass
2026-12-07T20:09:01,029 [main] INFO  a.f.a.t.p.p.TemporalPassImpl -   > Rewriting temporal operators...
2026-12-07T20:09:01,029 [main] INFO  a.f.a.t.p.p.TemporalPassImpl -   > No temporal property specified, nothing to encode
2026-12-07T20:09:01,029 [main] DEBUG a.f.a.i.p.PassChainExecutor - PASS #5: TemporalPass [OK]
2026-12-07T20:09:01,029 [main] INFO  a.f.a.i.p.PassChainExecutor - PASS #6: InlinePass
2026-12-07T20:09:01,030 [main] INFO  a.f.a.t.p.p.InlinePassImpl - Leaving only relevant operators: CInitPrimed, ChosenAboveTwo, Init, InitPrimed, Next
2026-12-07T20:09:01,032 [main] DEBUG a.f.a.i.p.PassChainExecutor - PASS #6: InlinePass [OK]
2026-12-07T20:09:01,032 [main] INFO  a.f.a.i.p.PassChainExecutor - PASS #7: PrimingPass
2026-12-07T20:09:01,035 [main] INFO  a.f.a.t.p.a.PrimingPassImpl -   > Introducing InitPrimed for Init'
2026-12-07T20:09:01,363 [main] DEBUG a.f.a.i.p.PassChainExecutor - PASS #7: PrimingPass [OK]
2026-12-07T20:09:01,363 [main] INFO  a.f.a.i.p.PassChainExecutor - PASS #8: VCGen
2026-12-07T20:09:01,364 [main] INFO  a.f.a.t.b.p.VCGenPassImpl -   > Producing verification conditions from the invariant ChosenAboveTwo
2026-12-07T20:09:01,374 [main] INFO  a.f.a.t.b.VCGenerator -   > VCGen produced 1 verification condition(s)
2026-12-07T20:09:01,384 [main] DEBUG a.f.a.i.p.PassChainExecutor - PASS #8: VCGen [OK]
2026-12-07T20:09:01,384 [main] INFO  a.f.a.i.p.PassChainExecutor - PASS #9: PreprocessingPass
2026-12-07T20:09:01,385 [main] INFO  a.f.a.t.p.p.PreproPassImpl -   > Before preprocessing: unique renaming
2026-12-07T20:09:01,392 [main] INFO  a.f.a.t.p.p.PreproPassImpl -  > Applying standard transformations:
2026-12-07T20:09:01,393 [main] INFO  a.f.a.t.p.p.PreproPassImpl -   > PrimePropagation
2026-12-07T20:09:01,394 [main] INFO  a.f.a.t.p.p.PreproPassImpl -   > Desugarer
2026-12-07T20:09:01,395 [main] INFO  a.f.a.t.p.p.PreproPassImpl -   > UniqueRenamer
2026-12-07T20:09:01,397 [main] INFO  a.f.a.t.p.p.PreproPassImpl -   > Normalizer
2026-12-07T20:09:01,399 [main] INFO  a.f.a.t.p.p.PreproPassImpl -   > SetMembershipSimplifier
2026-12-07T20:09:01,402 [main] INFO  a.f.a.t.p.p.PreproPassImpl -   > Keramelizer
2026-12-07T20:09:01,403 [main] INFO  a.f.a.t.p.p.PreproPassImpl -   > After preprocessing: UniqueRenamer
2026-12-07T20:09:01,406 [main] DEBUG a.f.a.i.p.PassChainExecutor - PASS #9: PreprocessingPass [OK]
2026-12-07T20:09:01,406 [main] INFO  a.f.a.i.p.PassChainExecutor - PASS #10: TransitionFinderPass
2026-12-07T20:09:01,425 [main] INFO  a.f.a.t.p.a.TransitionPassImpl -   > Found 1 initializing transitions
2026-12-07T20:09:01,428 [main] INFO  a.f.a.t.p.a.TransitionPassImpl -   > Found 1 transitions
2026-12-07T20:09:01,429 [main] INFO  a.f.a.t.p.a.TransitionPassImpl -   > No constant initializer
2026-12-07T20:09:01,430 [main] INFO  a.f.a.t.p.a.TransitionPassImpl -   > Applying unique renaming
2026-12-07T20:09:01,432 [main] DEBUG a.f.a.i.p.PassChainExecutor - PASS #10: TransitionFinderPass [OK]
2026-12-07T20:09:01,433 [main] INFO  a.f.a.i.p.PassChainExecutor - PASS #11: OptimizationPass
2026-12-07T20:09:01,437 [main] INFO  a.f.a.t.p.p.OptPassImpl -  > Applying optimizations:
2026-12-07T20:09:01,438 [main] INFO  a.f.a.t.p.p.OptPassImpl -   > ConstSimplifier
2026-12-07T20:09:01,441 [main] INFO  a.f.a.t.p.p.OptPassImpl -   > ExprOptimizer
2026-12-07T20:09:01,442 [main] INFO  a.f.a.t.p.p.OptPassImpl -   > SetMembershipSimplifier
2026-12-07T20:09:01,443 [main] INFO  a.f.a.t.p.p.OptPassImpl -   > ConstSimplifier
2026-12-07T20:09:01,444 [main] DEBUG a.f.a.i.p.PassChainExecutor - PASS #11: OptimizationPass [OK]
2026-12-07T20:09:01,444 [main] INFO  a.f.a.i.p.PassChainExecutor - PASS #12: AnalysisPass
2026-12-07T20:09:01,447 [main] INFO  a.f.a.t.b.p.AnalysisPassImpl -  > Marking skolemizable existentials and sets to be expanded...
2026-12-07T20:09:01,448 [main] INFO  a.f.a.t.b.p.AnalysisPassImpl -   > Skolemization
2026-12-07T20:09:01,449 [main] INFO  a.f.a.t.b.p.AnalysisPassImpl -   > Expansion
2026-12-07T20:09:01,450 [main] INFO  a.f.a.t.b.p.AnalysisPassImpl -   > Remove unused let-in defs
2026-12-07T20:09:01,452 [main] INFO  a.f.a.t.b.p.AnalysisPassImpl -  > Running analyzers...
2026-12-07T20:09:01,455 [main] INFO  a.f.a.t.b.p.AnalysisPassImpl -   > Introduced expression grades
2026-12-07T20:09:01,455 [main] DEBUG a.f.a.i.p.PassChainExecutor - PASS #12: AnalysisPass [OK]
2026-12-07T20:09:01,455 [main] INFO  a.f.a.i.p.PassChainExecutor - PASS #13: BoundedChecker
2026-12-07T20:09:01,498 [main] DEBUG a.f.a.t.b.s.Z3SolverContext - Creating Z3 solver context 0
2026-12-07T20:09:01,906 [main] DEBUG a.f.a.t.b.t.TransitionExecutorImpl - Step #0, transition #0
2026-12-07T20:09:01,906 [main] DEBUG a.f.a.t.b.t.TransitionExecutorImpl - Translating to SMT
2026-12-07T20:09:02,007 [main] DEBUG a.f.a.t.b.SeqModelChecker - Step 0: Transition #0. Is it enabled?
2026-12-07T20:09:02,011 [main] DEBUG a.f.a.t.b.SeqModelChecker - Step 0: Transition #0 is enabled
2026-12-07T20:09:02,011 [main] INFO  a.f.a.t.b.SeqModelChecker - State 0: Checking 1 state invariants
2026-12-07T20:09:02,014 [main] DEBUG a.f.a.t.b.SeqModelChecker - State 0: Checking state invariant 0
2026-12-07T20:09:02,022 [main] ERROR a.f.a.t.Tool\$ - Unhandled exception
scala.NotImplementedError: A set filter over InfSet[CellTFrom(Int)] is not implemented
	at at.forsyte.apalache.tla.bmcmt.rules.SetFilterRule.apply(SetFilterRule.scala:32)
	at at.forsyte.apalache.tla.bmcmt.SymbStateRewriterImpl.rewriteOnce(SymbStateRewriterImpl.scala:357)
	at at.forsyte.apalache.tla.bmcmt.SymbStateRewriterImpl.doRecursive\$1(SymbStateRewriterImpl.scala:390)
	at at.forsyte.apalache.tla.bmcmt.SymbStateRewriterImpl.rewriteUntilDone(SymbStateRewriterImpl.scala:424)
	at at.forsyte.apalache.tla.bmcmt.rules.ChooseOrGuessRule.apply(ChooseOrGuessRule.scala:43)
	at at.forsyte.apalache.tla.bmcmt.SymbStateRewriterImpl.rewriteOnce(SymbStateRewriterImpl.scala:357)
	at at.forsyte.apalache.tla.bmcmt.SymbStateRewriterImpl.doRecursive\$1(SymbStateRewriterImpl.scala:390)
	at at.forsyte.apalache.tla.bmcmt.SymbStateRewriterImpl.rewriteUntilDone(SymbStateRewriterImpl.scala:424)
	at at.forsyte.apalache.tla.bmcmt.rules.IntArithPacker.packArithExpr(IntArithPacker.scala:54)
	at at.forsyte.apalache.tla.bmcmt.rules.IntArithPacker.packArithExpr\$(IntArithPacker.scala:29)
	at at.forsyte.apalache.tla.bmcmt.rules.EqRule.packArithExpr(EqRule.scala:16)
	at at.forsyte.apalache.tla.bmcmt.rules.EqRule.apply(EqRule.scala:34)
	at at.forsyte.apalache.tla.bmcmt.SymbStateRewriterImpl.rewriteOnce(SymbStateRewriterImpl.scala:357)
	at at.forsyte.apalache.tla.bmcmt.SymbStateRewriterImpl.doRecursive\$1(SymbStateRewriterImpl.scala:390)
	at at.forsyte.apalache.tla.bmcmt.SymbStateRewriterImpl.rewriteUntilDone(SymbStateRewriterImpl.scala:424)
	at at.forsyte.apalache.tla.bmcmt.trex.TransitionExecutorImpl.assertState(TransitionExecutorImpl.scala:216)
	at at.forsyte.apalache.tla.bmcmt.trex.FilteredTransitionExecutor.assertState(FilteredTransitionExecutor.scala:137)
	at at.forsyte.apalache.tla.bmcmt.trex.ConstrainedTransitionExecutor.assertState(ConstrainedTransitionExecutor.scala:111)
	at at.forsyte.apalache.tla.bmcmt.SeqModelChecker.\$anonfun\$checkInvariants\$2(SeqModelChecker.scala:369)
	at at.forsyte.apalache.tla.bmcmt.SeqModelChecker.\$anonfun\$checkInvariants\$2\$adapted(SeqModelChecker.scala:355)
	at scala.collection.IterableOnceOps.foreach(IterableOnce.scala:630)
	at scala.collection.IterableOnceOps.foreach\$(IterableOnce.scala:628)
	at scala.collection.AbstractIterable.foreach(Iterable.scala:936)
	at scala.collection.IterableOps\$WithFilter.foreach(Iterable.scala:906)
	at at.forsyte.apalache.tla.bmcmt.SeqModelChecker.checkInvariants(SeqModelChecker.scala:355)
	at at.forsyte.apalache.tla.bmcmt.SeqModelChecker.\$anonfun\$prepareTransitionsAndCheckInvariants\$5(SeqModelChecker.scala:251)
	at scala.runtime.java8.JFunction1\$mcVI\$sp.apply(JFunction1\$mcVI\$sp.scala:18)
	at scala.collection.immutable.Range.foreach(Range.scala:256)
	at at.forsyte.apalache.tla.bmcmt.SeqModelChecker.prepareTransitionsAndCheckInvariants(SeqModelChecker.scala:213)
	at at.forsyte.apalache.tla.bmcmt.SeqModelChecker.makeStep(SeqModelChecker.scala:125)
	at at.forsyte.apalache.tla.bmcmt.SeqModelChecker.run(SeqModelChecker.scala:63)
	at at.forsyte.apalache.tla.bmcmt.passes.BoundedCheckerPassImpl.runIncrementalChecker(BoundedCheckerPassImpl.scala:177)
	at at.forsyte.apalache.tla.bmcmt.passes.BoundedCheckerPassImpl.execute(BoundedCheckerPassImpl.scala:129)
	at at.forsyte.apalache.infra.passes.PassChainExecutor.exec(PassChainExecutor.scala:70)
	at at.forsyte.apalache.infra.passes.PassChainExecutor.\$anonfun\$runPassOnModule\$3(PassChainExecutor.scala:59)
	at scala.util.Either.flatMap(Either.scala:360)
	at at.forsyte.apalache.infra.passes.PassChainExecutor.\$anonfun\$runPassOnModule\$1(PassChainExecutor.scala:57)
	at scala.collection.LinearSeqOps.foldLeft(LinearSeq.scala:183)
	at scala.collection.LinearSeqOps.foldLeft\$(LinearSeq.scala:179)
	at scala.collection.immutable.List.foldLeft(List.scala:79)
	at at.forsyte.apalache.infra.passes.PassChainExecutor.runOnPasses(PassChainExecutor.scala:50)
	at at.forsyte.apalache.infra.passes.PassChainExecutor.run(PassChainExecutor.scala:41)
	at at.forsyte.apalache.tla.tooling.opt.CheckCmd.\$anonfun\$run\$1(CheckCmd.scala:195)
	at at.forsyte.apalache.tla.tooling.opt.ApalacheCommand.runWithOptions(ApalacheCommand.scala:190)
	at at.forsyte.apalache.tla.tooling.opt.CheckCmd.run(CheckCmd.scala:191)
	at at.forsyte.apalache.tla.Tool\$.runCommand(Tool.scala:169)
	at at.forsyte.apalache.tla.Tool\$.runInScope(Tool.scala:148)
	at at.forsyte.apalache.tla.Tool\$.\$anonfun\$run\$1(Tool.scala:102)
	at scala.runtime.java8.JFunction0\$mcI\$sp.apply(JFunction0\$mcI\$sp.scala:17)
	at at.forsyte.apalache.io.OutputManager\$.\$anonfun\$withState\$1(OutputManager.scala:280)
	at java.base/jdk.internal.vm.ScopedValueContainer.runWithoutScope(ScopedValueContainer.java:112)
	at java.base/jdk.internal.vm.ScopedValueContainer.run(ScopedValueContainer.java:98)
	at java.base/java.lang.ScopedValue\$Carrier.run(ScopedValue.java:466)
	at at.forsyte.apalache.io.OutputManager\$.at\$forsyte\$apalache\$io\$OutputManager\$\$withState(OutputManager.scala:280)
	at at.forsyte.apalache.io.OutputManager\$Scope.run(OutputManager.scala:253)
	at at.forsyte.apalache.io.OutputManager\$.withScope(OutputManager.scala:259)
	at at.forsyte.apalache.tla.Tool\$.run(Tool.scala:102)
	at at.forsyte.apalache.tla.Tool\$.main(Tool.scala:38)
	at at.forsyte.apalache.tla.Tool.main(Tool.scala)
```
</details>

## System information

- Apalache version: `0.63.0 build 67b8ec6`
- OS: `Linux`
- JDK version: `25.0.5`

## Triage checklist (for maintainers)

<!-- This section is for maintainers -->

- [ ] Reproduce the bug on the main development branch.
- [ ] Add the issue to the apalache GitHub project.
- [ ] If the bug is high impact, ensure someone available is assigned to fix it.

