package body Monitor_Package is

  task body Monitor is
  begin
    loop
      select
        accept Enter;
      or
        terminate;
      end select;

      select
        accept Leave;
      or
        terminate;
      end select;
    end loop;
  end Monitor;

  task body Condition is
    My_Count: Natural := 0;
  begin
    loop
      select
        accept Pre_Wait do
          My_Count := My_Count + 1;
        end Pre_Wait;

        select
          accept Wait do
            loop
              select
                accept Signal do
                  My_Count := My_Count - 1;
                end Signal;
                exit;
              or
                accept Waiting(B: out Boolean) do
                  B := True;
                end Waiting;
              or
                terminate;
              end select;
            end loop;
          end Wait;
        or
          terminate;
        end select;

      or
        accept Signal do
          if My_Count > 0 then
            My_Count := My_Count - 1;
          end if;
        end Signal;
      or
        accept Waiting(B: out Boolean) do
          B := My_Count > 0;
        end Waiting;
      or
        terminate;
      end select;
    end loop;
  end Condition;

  procedure Wait(C: in out Condition) is
  begin
    C.Pre_Wait;
    Monitor.Leave;
    C.Wait;
    Monitor.Enter;
  end Wait;

  function Non_Empty(C: Condition) return Boolean is
    B: Boolean;
  begin
    C.Waiting(B);
    return B;
  end Non_Empty;

end Monitor_Package;
