with Ada.Text_IO; use Ada.Text_IO;
with Ada.Numerics.Float_Random; use Ada.Numerics.Float_Random;
with Random_Seeds; use Random_Seeds;
with Ada.Real_Time; use Ada.Real_Time;

procedure Mutex_Template is

   -- Processes
   Nr_Of_Processes : constant Integer := 15;

   Min_Steps : constant Integer := 50;
   Max_Steps : constant Integer := 100;

   Min_Delay : constant Duration := 0.01;
   Max_Delay : constant Duration := 0.05;

   -- States of a Process (Expanded for Szymański's Algorithm)
   type Process_State is (
      Local_Section,
      Entry_Protocol_1,   -- Corresponds to flag[self] = 1 (Standing outside waiting room)
      Entry_Protocol_2,   -- Corresponds to flag[self] = 2 (Waiting for other processes to enter)
      Entry_Protocol_3,   -- Corresponds to flag[self] = 3 (Standing in doorway)
      Entry_Protocol_4,   -- Corresponds to flag[self] = 4 (The door is closed)
      Critical_Section,   -- In the critical section (flag is 4)
      Exit_Protocol       -- In the exit protocol (flag is 4, then to 0)
   );

   -- 2D Board display board
   Board_Width  : constant Integer := Nr_Of_Processes;
   Board_Height : constant Integer := Process_State'Pos(Process_State'Last) + 1;

   -- Timing
   Start_Time : Time := Clock; -- global starting time

   -- Random seeds for the tasks' random number generators
   Seeds : Seed_Array_Type(1 .. Nr_Of_Processes) := Make_Seeds(Nr_Of_Processes);

   --- Types, procedures and functions ---

   -- Positions on the board
   type Position_Type is record
      X : Integer range 0 .. Board_Width - 1;
      Y : Integer range 0 .. Board_Height - 1;
   end record;

   -- Traces of Processes
   type Trace_Type is record
      Time_Stamp : Duration;
      Id         : Integer;
      Position   : Position_Type;
      Symbol     : Character;
   end record;

   -- Trace_Array_Type needs enough capacity for all steps and state changes
   type Trace_Array_Type is array(0 .. Max_Steps * Process_State'Size * 10) of Trace_Type;

   type Traces_Sequence_Type is record
      Last       : Integer := -1;
      Trace_Array : Trace_Array_Type;
   end record;

   -- Type for flags and sets of allowed flag values
   type Flag_Value_Type is new Integer range 0 .. 4;
   type Flags_Array_Type is array (0 .. Nr_Of_Processes - 1) of Flag_Value_Type;
   -- New named type for sets of allowed flag values (unconstrained array)
   type Flag_Value_Set_Type is array (Integer range <>) of Flag_Value_Type;

   procedure Print_Trace(Trace : Trace_Type) is
      Symbol_Str : constant String := (1 => Trace.Symbol); -- Single character as a string
   begin
      Put_Line(
         Duration'Image(Trace.Time_Stamp) & " " &
         Integer'Image(Trace.Id) & " " &
         Integer'Image(Trace.Position.X) & " " &
         Integer'Image(Trace.Position.Y) & " " &
         Symbol_Str
      );
   end Print_Trace;

   procedure Print_Traces(Traces : Traces_Sequence_Type) is
   begin
      for I in 0 .. Traces.Last loop
         Print_Trace(Traces.Trace_Array(I));
      end loop;
   end Print_Traces;

   -- Protected Object for managing shared flags (equivalent to a mutex for the flags array)
   protected Flags_Manager is
      function Get_Flag(Id : Integer) return Flag_Value_Type;
      procedure Set_Flag(Id : Integer; Value : Flag_Value_Type);
      function All_Flags_Match_Any_Of(Allowed_Values : Flag_Value_Set_Type) return Boolean;
      function All_Less_Id_Match_Any_Of(Current_Id : Integer; Allowed_Values : Flag_Value_Set_Type) return Boolean;
      function All_Greater_Id_Match_Any_Of(Current_Id : Integer; Allowed_Values : Flag_Value_Set_Type) return Boolean;
      function Any_Flag_Is(Value : Flag_Value_Type) return Boolean;
   private
      Flags : Flags_Array_Type; -- Declaration without initialization here
   end Flags_Manager;

   protected body Flags_Manager is
      -- Initialization of Flags happens here when the protected object is created
      -- pragma Initialize_Scalars (Flags, 0); -- Initializes all flags to 0 (Local_Section)

      function Get_Flag(Id : Integer) return Flag_Value_Type is
      begin
         return Flags(Id);
      end Get_Flag;

      procedure Set_Flag(Id : Integer; Value : Flag_Value_Type) is
      begin
         Flags(Id) := Value;
      end Set_Flag;

      -- Helper function to check if a value is in a given set
      function Is_Value_In_Allowed(Value : Flag_Value_Type; Allowed_Values : Flag_Value_Set_Type) return Boolean is
      begin
         for Allowed_Val of Allowed_Values loop
            if Value = Allowed_Val then
               return True;
            end if;
         end loop;
         return False;
      end Is_Value_In_Allowed;

      function All_Flags_Match_Any_Of(Allowed_Values : Flag_Value_Set_Type) return Boolean is
      begin
         for I in Flags'Range loop
            if not Is_Value_In_Allowed(Flags(I), Allowed_Values) then
               return False;
            end if;
         end loop;
         return True;
      end All_Flags_Match_Any_Of;

      function All_Less_Id_Match_Any_Of(Current_Id : Integer; Allowed_Values : Flag_Value_Set_Type) return Boolean is
      begin
         -- Iterate through processes with IDs lower than Current_Id
         for I in 0 .. Current_Id - 1 loop
            if not Is_Value_In_Allowed(Flags(I), Allowed_Values) then
               return False;
            end if;
         end loop;
         return True;
      end All_Less_Id_Match_Any_Of;

      function All_Greater_Id_Match_Any_Of(Current_Id : Integer; Allowed_Values : Flag_Value_Set_Type) return Boolean is
      begin
         -- Iterate through processes with IDs higher than Current_Id
         -- Ensure the range is valid, especially for the last process (Current_Id = Nr_Of_Processes - 1)
         for I in Current_Id + 1 .. Flags'Last loop
             if not Is_Value_In_Allowed(Flags(I), Allowed_Values) then
                return False;
             end if;
         end loop;
         return True;
      end All_Greater_Id_Match_Any_Of;

      function Any_Flag_Is(Value : Flag_Value_Type) return Boolean is
      begin
         for I in Flags'Range loop
            if Flags(I) = Value then
               return True;
            end if;
         end loop;
         return False;
      end Any_Flag_Is;

   end Flags_Manager;


   -- Task Printer collects and prints reports of traces and the line with the parameters
   task Printer is
      entry Report(Traces : Traces_Sequence_Type);
   end Printer;

   task body Printer is
   begin
      -- Collect and print the traces from all processes
      for I in 1 .. Nr_Of_Processes loop
         accept Report(Traces : Traces_Sequence_Type) do
            Print_Traces(Traces);
         end Report;
      end loop;

      -- Print the line with the parameters needed for display script:
      Put(
         "-1 " &
         Integer'Image(Nr_Of_Processes) & " " &
         Integer'Image(Board_Width) & " " &
         Integer'Image(Board_Height) & " "
      );
      -- Print state names (labels for Y-axis on the display)
      for I in Process_State'Range loop
         Put(I'Image & ";"); -- Uses the Image attribute of the enumeration type
      end loop;
      Put_Line("SZYMANSKI_ALGORITHM;"); -- Label for the algorithm used

   end Printer;


   -- Process record type
   type Process_Type is record
      Id       : Integer;
      Symbol   : Character;
      Position : Position_Type;
   end record;

   -- Task type for each process
   task type Process_Task_Type is
      entry Init(Id : Integer; Seed : Integer; Symbol : Character);
      entry Start;
   end Process_Task_Type;

   task body Process_Task_Type is
      G           : Generator;
      Process     : Process_Type;
      Time_Stamp  : Duration;
      Nr_of_Steps : Integer;
      Traces      : Traces_Sequence_Type;

      -- Stores the current state of the process into its local trace sequence
      procedure Store_Trace is
      begin
         Traces.Last := Traces.Last + 1;
         -- Handle potential overflow if Max_Steps * Nr_Of_States is too large
         if Traces.Last >= Traces.Trace_Array'Length then
            -- This is a simple error handling; for production, might need dynamic arrays
            Put_Line("Warning: Trace buffer full for Process " & Integer'Image(Process.Id));
            Traces.Last := Traces.Trace_Array'Last; -- Cap at max
         end if;

         Traces.Trace_Array(Traces.Last) := (
            Time_Stamp => Time_Stamp,
            Id         => Process.Id,
            Position   => Process.Position,
            Symbol     => Process.Symbol
         );
      end Store_Trace;

      -- Helper to convert Process_State to corresponding Flag_Value_Type
      function State_To_Flag_Value(State : Process_State) return Flag_Value_Type is
      begin
         case State is
            when Local_Section    => return 0;
            when Entry_Protocol_1 => return 1;
            when Entry_Protocol_2 => return 2;
            when Entry_Protocol_3 => return 3;
            when Entry_Protocol_4 => return 4;
            when Critical_Section => return 4; -- Flag is 4 while in CS
            when Exit_Protocol    => return 4; -- Flag is 4 during Exit
         end case;
      end State_To_Flag_Value;

      -- Changes the process's state, updates its position, global flag, and stores trace
      procedure Change_State(State : Process_State) is
      begin
         Time_Stamp := To_Duration(Clock - Start_Time); -- reads global clock
         Process.Position.Y := Process_State'Pos(State); -- Update Y-coordinate to state's position
         Flags_Manager.Set_Flag(Process.Id, State_To_Flag_Value(State)); -- Update global flag
         Store_Trace;
      end Change_State;

   begin
      -- Initialization of the process task
      accept Init(Id : Integer; Seed : Integer; Symbol : Character) do
         Reset(G, Seed);
         Process.Id := Id;
         Process.Symbol := Symbol;
         -- Initial position on the board (X=Id, Y=Local_Section)
         Process.Position := (
            X => Id,
            Y => Process_State'Pos(Local_Section)
         );
         -- Determine number of steps for this process
         Nr_of_Steps := Min_Steps + Integer(Float(Max_Steps - Min_Steps) * Random(G));
         Time_Stamp := To_Duration(Clock - Start_Time); -- Get initial timestamp
         Store_Trace; -- Store initial state
      end Init;

      -- Wait for all tasks to be initialized before starting the main loop
      accept Start do
         null;
      end Start;

      -- Main loop for process simulation (Szymański's Algorithm)
      -- Changed loop bounds for a more complete simulation per process
      for Step in 0 .. Nr_of_Steps loop
         -- LOCAL_SECTION
         delay Min_Delay + (Max_Delay - Min_Delay) * Duration(Random(G));
         Change_State(Local_Section); -- Ensure flag is 0

         -- ENTRY PROTOCOL (Szymański's Algorithm)
         -- 1. flag[self] <- 1 (Standing outside waiting room)
         Change_State(Entry_Protocol_1);

         -- 2. await(all flag[j] ∈ {0, 1, 2} for all j) -- Wait for open door
         loop
            exit when Flags_Manager.All_Flags_Match_Any_Of( (0, 1, 2) );
            delay Min_Delay / 2.0; -- Small delay to prevent busy-waiting
         end loop;

         -- 3. flag[self] <- 3 (Standing in doorway)
         Change_State(Entry_Protocol_3);

         -- 4. if any flag[j] = 1 (for any j != self): -- Another process is waiting to enter
         if Flags_Manager.Any_Flag_Is(1) then
            -- 5. flag[self] <- 2 (Waiting for other processes to enter)
            Change_State(Entry_Protocol_2);
            -- 6. await(any flag[j] = 4 (for any j != self)) -- Wait for a process to enter and close the door
            loop
               exit when Flags_Manager.Any_Flag_Is(4);
               delay Min_Delay / 2.0;
            end loop;
         end if;

         -- 7. flag[self] <- 4 (The door is closed)
         Change_State(Entry_Protocol_4);

         -- 8. await(all flag[j] ∈ {0, 1} for all j < self) -- Wait for everyone of lower ID to finish exit protocol
         loop
            exit when Flags_Manager.All_Less_Id_Match_Any_Of(Process.Id, (0, 1));
            delay Min_Delay / 2.0;
         end loop;

         -- CRITICAL SECTION
         Change_State(Critical_Section);
         delay Min_Delay + (Max_Delay - Min_Delay) * Duration(Random(G));

         -- EXIT PROTOCOL
         Change_State(Exit_Protocol);
         -- 9. await(all flag[j] ∈ {0, 1, 4} for all j > self)
         -- Ensure everyone in the waiting room has realized that the door is supposed to be closed
         loop
            exit when Flags_Manager.All_Greater_Id_Match_Any_Of(Process.Id, (0, 1, 4));
            delay Min_Delay / 2.0;
         end loop;

         -- 10. flag[self] <- 0 (Leave. Reopen door if nobody is still in the waiting room)
         -- The state change to Local_Section handles setting flag to 0 implicitly.
         Change_State(Local_Section);
      end loop;

      Printer.Report(Traces); -- Report traces to the Printer task
   end Process_Task_Type;


   -- Local declarations for the main task
   Process_Tasks : array (0 .. Nr_Of_Processes - 1) of Process_Task_Type;
   Symbol        : Character := 'A';

begin
   -- Initialize all traveler tasks
   for I in Process_Tasks'Range loop
      -- Pass ID, a unique seed, and a symbol for each process
      Process_Tasks(I).Init(I, Seeds(I + 1), Symbol);
      Symbol := Character'Succ(Symbol); -- Increment symbol for the next process
   end loop;

   -- Start all traveler tasks
   for I in Process_Tasks'Range loop
      Process_Tasks(I).Start;
   end loop;

end Mutex_Template;