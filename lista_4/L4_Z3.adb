with Ada.Text_IO;
with Ada.Calendar;
with Ada.Real_Time;
with Monitor_Package;

procedure Main is

  use Ada.Text_IO;
  use Monitor_Package;

  C : Condition;
  Num_Iterations : constant := 5;

  task type Worker(Id : Positive) is
  end Worker;

  task body Worker is
  begin
    for Iter in 1 .. Num_Iterations loop
      delay Duration(Id) * 0.5;  -- lekko rozdziela wątki czasowo

      Put_Line("Worker" & Id'Image & " (iteration " & Iter'Image & ") wants to enter monitor");
      Monitor.Enter;
      Put_Line("Worker" & Id'Image & " entered monitor");

      if Id = 1 then
        Put_Line("Worker 1 (iteration" & Iter'Image & ") waiting on condition");
        Wait(C);
        Put_Line("Worker 1 (iteration" & Iter'Image & ") was signaled");
      else
        delay 0.5;  -- żeby Worker 1 zdążył poczekać
        Put_Line("Worker 2 (iteration" & Iter'Image & ") signaling condition");
        C.Signal;
      end if;

      Put_Line("Worker" & Id'Image & " (iteration " & Iter'Image & ") leaving monitor");
      Monitor.Leave;

      -- krótka pauza między iteracjami
      delay 0.2;
    end loop;
  end Worker;

  W1 : Worker(1);
  W2 : Worker(2);

begin
  null;
end Main;
