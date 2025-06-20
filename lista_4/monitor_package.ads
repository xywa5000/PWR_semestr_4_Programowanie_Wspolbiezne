package Monitor_Package is

  task Monitor is
    entry Enter;
    entry Leave;
  end Monitor;

  task type Condition is
    entry Pre_Wait;
    entry Wait;
    entry Signal;
    entry Waiting(B: out Boolean);
  end Condition;

  procedure Wait(C: in out Condition);
  function Non_Empty(C: Condition) return Boolean;

end Monitor_Package;
