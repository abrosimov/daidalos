// The algorithm of Counter.tla, written by hand in Quint: processes increment
// a shared counter in two steps (read, then write the value read plus one),
// and a lock keeps them apart. UseLock = false removes the lock.
//
// The PlusCal labels are the values of pc, as in the TLA+ translation, so that
// a trace reads the same in both languages.
module counter {
  const Procs: Set[str]
  const Increments: int
  const UseLock: bool

  var pc: str -> str
  var counter: int
  var lock: bool
  var tmp: str -> int
  var done: str -> int

  action init = all {
    counter' = 0,
    lock' = false,
    tmp' = Procs.mapBy(_ => 0),
    done' = Procs.mapBy(_ => 0),
    pc' = Procs.mapBy(_ => "Loop"),
  }

  action loopStep(self: str): bool = all {
    pc.get(self) == "Loop",
    pc' = if (done.get(self) < Increments) pc.set(self, "Acquire") else pc.set(self, "Done"),
    counter' = counter, lock' = lock, tmp' = tmp, done' = done,
  }

  action acquire(self: str): bool = all {
    pc.get(self) == "Acquire",
    UseLock implies not(lock),
    lock' = true,
    pc' = pc.set(self, "Read"),
    counter' = counter, tmp' = tmp, done' = done,
  }

  action readStep(self: str): bool = all {
    pc.get(self) == "Read",
    tmp' = tmp.set(self, counter),
    pc' = pc.set(self, "Write"),
    counter' = counter, lock' = lock, done' = done,
  }

  action writeStep(self: str): bool = all {
    pc.get(self) == "Write",
    counter' = tmp.get(self) + 1,
    done' = done.set(self, done.get(self) + 1),
    lock' = false,
    pc' = pc.set(self, "Loop"),
    tmp' = tmp,
  }

  action worker(self: str): bool = any {
    loopStep(self), acquire(self), readStep(self), writeStep(self),
  }

  val allDone = Procs.forall(p => pc.get(p) == "Done")

  // PlusCal's stuttering step at termination, which keeps TLC from reporting a
  // deadlock once every process is done.
  action terminating = all {
    allDone,
    pc' = pc, counter' = counter, lock' = lock, tmp' = tmp, done' = done,
  }

  action step = any {
    nondet self = Procs.oneOf()
    worker(self),
    terminating,
  }

  // The step without the stuttering step at termination: once every process
  // is done, nothing is enabled.
  action stepWithoutTermination = {
    nondet self = Procs.oneOf()
    worker(self)
  }

  val CriticalSection = Set("Read", "Write")

  val TypeOK = and {
    counter >= 0,
    Procs.forall(p => done.get(p).in(0.to(Increments))),
    Procs.forall(p => pc.get(p).in(Set("Loop", "Acquire", "Read", "Write", "Done"))),
  }

  val MutualExclusion =
    tuples(Procs, Procs).forall(((p, q)) =>
      (pc.get(p).in(CriticalSection) and pc.get(q).in(CriticalSection)) implies p == q)

  // As in Counter_done.cfg: NeverAllDone fails exactly when some behaviour
  // lets every process finish, so a run that violates it is a witness.
  val NeverAllDone = not(allDone)

  // Liveness, checked by TLC on the module quint compile generates, never by
  // Apalache. Termination holds only under weak fairness: without it the
  // system may stutter for ever before any process finishes.
  temporal Termination = eventually(allDone)
  temporal FairTermination =
    weakFair(step, (pc, counter, lock, tmp, done)) implies eventually(allDone)
}

// The instance of Counter.cfg: two processes, two increments each, with the
// lock.
module counterLock {
  import counter(Procs = Set("p1", "p2"), Increments = 2, UseLock = true).*

  run twoIncrementsTest =
    init
      .then(5.reps(_ => step))
      .expect(MutualExclusion)

  // p1 runs alone to the end: Loop, Acquire, Read, Write twice, then Loop.
  run p1AloneTest =
    init
      .then(9.reps(_ => worker("p1")))
      .expect(pc.get("p1") == "Done" and counter == 2 and not(lock))
}

// The instance of Counter_nolock.cfg: the same, without the lock.
module counterNoLock {
  import counter(Procs = Set("p1", "p2"), Increments = 2, UseLock = false).*

  // Deliberately failing: p1 and then p2 take the lock that does not exclude
  // them and both reach Read.
  run bothReadTest =
    init
      .then(worker("p1")).then(worker("p1"))
      .then(worker("p2")).then(worker("p2"))
      .expect(MutualExclusion)
}
