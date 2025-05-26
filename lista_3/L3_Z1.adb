with Ada.Text_IO;               use Ada.Text_IO;
with Ada.Numerics.Float_Random; use Ada.Numerics.Float_Random;
with Random_Seeds;              use Random_Seeds;
with Ada.Real_Time;             use Ada.Real_Time;

procedure Bakery_Algorithm is

   -- Processes
   Nr_Of_Processes : constant Integer := 15;

   Min_Steps : constant Integer := 50;
   Max_Steps : constant Integer := 100;

   Min_Delay : constant Duration := 0.01;
   Max_Delay : constant Duration := 0.05;

   -- States of a Process
   type Process_State is
     (Local_Section, Entry_Protocol, Critical_Section, Exit_Protocol);

   -- 2D Board display board
   Board_Width  : constant Integer := Nr_Of_Processes;
   Board_Height : constant Integer :=
     Process_State'Pos (Process_State'Last) + 1;

   -- Timing
   Start_Time : Time := Clock; -- global starting time

   -- Random seeds for the tasks' random number generators
   Seeds : Seed_Array_Type (1 .. Nr_Of_Processes) :=
     Make_Seeds (Nr_Of_Processes);

   -- Types, procedures and functions

   -- Positions on the board
   type Position_Type is record
      X : Integer range 0 .. Board_Width - 1;
      Y : Integer range 0 .. Board_Height - 1;
   end record;

   -- traces of Processes
   type Trace_Type is record
      Time_Stamp : Duration;
      Id         : Integer;
      Position   : Position_Type;
      Symbol     : Character;
   end record;

   type Trace_Array_Type is array (0 .. Max_Steps) of Trace_Type;

   type Traces_Sequence_Type is record
      Last        : Integer := -1;
      Trace_Array : Trace_Array_Type;
   end record;

   procedure Print_Trace (Trace : Trace_Type) is
      Symbol : String := (' ', Trace.Symbol);
   begin
      Put_Line
        (Duration'Image (Trace.Time_Stamp)
         & " "
         & Integer'Image (Trace.Id)
         & " "
         & Integer'Image (Trace.Position.X)
         & " "
         & Integer'Image (Trace.Position.Y)
         & " "
         & (' ', Trace.Symbol));
   end Print_Trace;

   procedure Print_Traces (Traces : Traces_Sequence_Type) is
   begin
      for I in 0 .. Traces.Last loop
         Print_Trace (Traces.Trace_Array (I));
      end loop;
   end Print_Traces;

   protected Ticket_Monitor is
      procedure Update (Max : Integer);
      function Get return Integer;
   private
      Global_Max : Integer := 0;
   end Ticket_Monitor;

   protected body Ticket_Monitor is
      procedure Update (Max : Integer) is
      begin
         if Max > Global_Max then
            Global_Max := Max;
         end if;
      end Update;

      function Get return Integer is
      begin
         return Global_Max;
      end Get;
   end Ticket_Monitor;

   -- task Printer collects and prints reports of traces and the line with the parameters
   task Printer is
      entry Report (Traces : Traces_Sequence_Type);
   end Printer;

   task body Printer is
   begin
      -- Collect and print the traces
      for I in 1 .. Nr_Of_Processes loop
         accept Report (Traces : Traces_Sequence_Type) do
            Print_Traces (Traces);
         end Report;
      end loop;

      -- Print the line with the parameters needed for display script:

      Put
        ("-1 "
         & Integer'Image (Nr_Of_Processes)
         & " "
         & Integer'Image (Board_Width)
         & " "
         & Integer'Image (Board_Height)
         & " ");
      for I in Process_State'Range loop
         Put (I'Image & ";");
      end loop;
      Put_Line ("MAX_TICKET=" & Integer'Image (Ticket_Monitor.Get) & ";");
   end Printer;

   -- Processes
   type Process_Type is record
      Id       : Integer;
      Symbol   : Character;
      Position : Position_Type;
   end record;

   task type Process_Task_Type is
      entry Init (Id : Integer; Seed : Integer; Symbol : Character);
      entry Start;
   end Process_Task_Type;

   -- Shared variables for Bakery algorithm
   Choosing : array (0 .. Nr_Of_Processes - 1) of Boolean := (others => False);
   Ticket   : array (0 .. Nr_Of_Processes - 1) of Integer := (others => 0);

   task body Process_Task_Type is
      G                : Generator;
      Process          : Process_Type;
      Time_Stamp       : Duration;
      Nr_of_Steps      : Integer;
      Traces           : Traces_Sequence_Type;
      Local_Max_Ticket : Integer := 0;

      procedure Store_Trace is
      begin
         Traces.Last := Traces.Last + 1;
         Traces.Trace_Array (Traces.Last) :=
           (Time_Stamp => Time_Stamp,
            Id         => Process.Id,
            Position   => Process.Position,
            Symbol     => Process.Symbol);
      end Store_Trace;

      procedure Change_State (State : Process_State) is
      begin
         Time_Stamp := To_Duration (Clock - Start_Time);
         Process.Position.Y := Process_State'Pos (State);
         Store_Trace;
      end Change_State;

      procedure Entry_Protocol is
         Max_Ticket : Integer := 0;
      begin
         Choosing (Process.Id) := True;
         for I in Ticket'Range loop
            if Ticket (I) > Max_Ticket then
               Max_Ticket := Ticket (I);
            end if;
         end loop;
         Ticket (Process.Id) := Max_Ticket + 1;
         Local_Max_Ticket :=
           Integer'Max (Local_Max_Ticket, Ticket (Process.Id));
         Choosing (Process.Id) := False;

         for J in 0 .. Nr_Of_Processes - 1 loop
            if J /= Process.Id then
               while Choosing (J) loop
                  null;
               end loop;
               loop
                  exit when
                    Ticket (J) = 0
                    or else Ticket (J) > Ticket (Process.Id)
                    or else (Ticket (J) = Ticket (Process.Id)
                             and then J > Process.Id);
               end loop;
            end if;
         end loop;
      end Entry_Protocol;

      procedure Exit_Protocol is
      begin
         Ticket (Process.Id) := 0;
         delay Min_Delay + (Max_Delay - Min_Delay) * Duration (Random (G));
      end Exit_Protocol;

   begin
      accept Init (Id : Integer; Seed : Integer; Symbol : Character) do
         Reset (G, Seed);
         Process.Id := Id;
         Process.Symbol := Symbol;
         Process.Position := (X => Id, Y => Process_State'Pos (Local_Section));
         Nr_of_Steps :=
           Min_Steps + Integer (Float (Max_Steps - Min_Steps) * Random (G));
         Time_Stamp := To_Duration (Clock - Start_Time);
         Store_Trace;
      end Init;

      accept Start do
         null;
      end Start;

      for Step in 0 .. Nr_of_Steps / 4 - 1 loop
         -- LOCAL_SECTION - start
         delay Min_Delay + (Max_Delay - Min_Delay) * Duration (Random (G));
         -- LOCAL_SECTION - end

         -- ENTRY_PROTOCOL - start
         Change_State (Entry_Protocol);
         Entry_Protocol;
         -- ENTRY_PROTOCOL - end
         
         -- CRITICAL_SECTION - start
         Change_State (Critical_Section);
         delay Min_Delay + (Max_Delay - Min_Delay) * Duration (Random (G));
         -- CRITICAL_SECTION - end

         -- EXIT_PROTOCOL - start
         Change_State (Exit_Protocol);
         Exit_Protocol;
         -- EXIT_PROTOCOL - end

         Change_State (Local_Section);
      end loop;

      Ticket_Monitor.Update (Local_Max_Ticket);
      Printer.Report (Traces);
   end Process_Task_Type;

   -- local for main task
   Process_Tasks : array (0 .. Nr_Of_Processes - 1) of Process_Task_Type;
   Symbol        : Character := 'A';

begin
   -- init traveler tasks
   for I in Process_Tasks'Range loop
      Process_Tasks (I).Init (I, Seeds (I + 1), Symbol);
      Symbol := Character'Succ (Symbol);
   end loop;

   -- start traveler tasks
   for I in Process_Tasks'Range loop
      Process_Tasks (I).Start;
   end loop;
   
end Bakery_Algorithm;
