with Ada.Text_IO;               use Ada.Text_IO;
with Ada.Numerics.Float_Random; use Ada.Numerics.Float_Random;
with Random_Seeds;              use Random_Seeds;
with Ada.Real_Time;             use Ada.Real_Time;

procedure Travelers is

   -- Travelers moving on the board

   Nr_Of_Travelers : constant Integer := 10;

   Min_Steps : constant Integer := 10;
   Max_Steps : constant Integer := 100;

   Min_Delay : constant Duration := 0.05;
   Max_Delay : constant Duration := 0.15;

   -- Travelers moving on the board

   Nr_Of_Wildlings : constant Integer := 10;

   Min_Life_Time : constant Duration := 0.25;
   Max_Life_Time : constant Duration := 0.45;

   -- 2D Board with torus topology

   Board_Width  : constant Integer := 10;
   Board_Height : constant Integer := 10;

   -- Timing

   Start_Time : Time := Clock;  -- global starting time

   -- Random seeds for the tasks' random number generators

   Travelers_Seeds : Seed_Array_Type (1 .. Nr_Of_Travelers) :=
     Make_Seeds (Nr_Of_Travelers);
   
   Wildlings_Seeds : Seed_Array_Type (1 .. Nr_Of_Wildlings) :=
     Make_Seeds (Nr_Of_Wildlings);

   -- Types, procedures and functions

   -- Postitions on the board
   type Position_Type is record
      X : Integer range 0 .. Board_Width - 1;
      Y : Integer range 0 .. Board_Height - 1;
   end record;

   -- Protected Field
   protected type Field is
      procedure Try_Occupy (Traveler_Id : Integer; Occupied_By : out Integer);
      procedure Leave (Traveler_Id : Integer);
   private
      Occupant_Id : Integer := -1; -- -1 oznacza, że pole jest wolne
   end Field;

   protected body Field is
      procedure Try_Occupy (Traveler_Id : Integer; Occupied_By : out Integer)
      is
      begin
         if Occupant_Id = -1 then
            Occupant_Id := Traveler_Id;
            Occupied_By := -1; -- Pole było wolne, zajęte

         else
            Occupied_By := Occupant_Id; -- Pole zajęte
         end if;
      end Try_Occupy;

      procedure Leave (Traveler_Id : Integer) is
      begin
         if Occupant_Id = Traveler_Id then
            Occupant_Id := -1;
         end if;
      end Leave;
   end Field;

   -- Board is now an array of protected Fields
   type Board_Matrix is array (Integer range <>, Integer range <>) of Field;
   Board : Board_Matrix (0 .. Board_Width - 1, 0 .. Board_Height - 1);

   -- elementary steps
   procedure Move_Down
     (Traveler_Id : Integer;
      Position    : in out Position_Type;
      Flag        : in out Boolean;
      Time_Stamp  : in out Duration)
   is
      New_Y       : constant Integer := (Position.Y + 1) mod Board_Height;
      Old_X       : constant Integer := Position.X;
      Old_Y       : constant Integer := Position.Y;
      Occupied_By : Integer;
   begin
      Board (Position.X, New_Y).Try_Occupy (Traveler_Id, Occupied_By);
      if Occupied_By = -1 then
         Board (Old_X, Old_Y).Leave (Traveler_Id);
         Position.Y := New_Y;
         Flag := True;
      else
         Flag := False;
         delay Max_Delay;
         Board (Position.X, New_Y).Try_Occupy (Traveler_Id, Occupied_By);
         if Occupied_By = -1 then
            Board (Old_X, Old_Y).Leave (Traveler_Id);
            Position.Y := New_Y;
            Flag := True;
         end if;
      end if;
      Time_Stamp := To_Duration (Clock - Start_Time);
   end Move_Down;

   procedure Move_Up
     (Traveler_Id : Integer;
      Position    : in out Position_Type;
      Flag        : in out Boolean;
      Time_Stamp  : in out Duration)
   is
      New_Y       : constant Integer :=
        (Position.Y + Board_Height - 1) mod Board_Height;
      Old_X       : constant Integer := Position.X;
      Old_Y       : constant Integer := Position.Y;
      Occupied_By : Integer;
   begin
      Board (Position.X, New_Y).Try_Occupy (Traveler_Id, Occupied_By);
      if Occupied_By = -1 then
         Board (Old_X, Old_Y).Leave (Traveler_Id);
         Position.Y := New_Y;
         Flag := True;
      else
         Flag := False;
         delay Max_Delay;
         Board (Position.X, New_Y).Try_Occupy (Traveler_Id, Occupied_By);
         if Occupied_By = -1 then
            Board (Old_X, Old_Y).Leave (Traveler_Id);
            Position.Y := New_Y;
            Flag := True;
         end if;
      end if;
      Time_Stamp := To_Duration (Clock - Start_Time);
   end Move_Up;

   procedure Move_Right
     (Traveler_Id : Integer;
      Position    : in out Position_Type;
      Flag        : in out Boolean;
      Time_Stamp  : in out Duration)
   is
      New_X       : constant Integer := (Position.X + 1) mod Board_Width;
      Old_X       : constant Integer := Position.X;
      Old_Y       : constant Integer := Position.Y;
      Occupied_By : Integer;
   begin
      Board (New_X, Position.Y).Try_Occupy (Traveler_Id, Occupied_By);
      if Occupied_By = -1 then
         Board (Old_X, Old_Y).Leave (Traveler_Id);
         Position.X := New_X;
         Flag := True;
      else
         Flag := False;
         delay Max_Delay;
         Board (New_X, Position.Y).Try_Occupy (Traveler_Id, Occupied_By);
         if Occupied_By = -1 then
            Board (Old_X, Old_Y).Leave (Traveler_Id);
            Position.X := New_X;
            Flag := True;
         end if;
      end if;
      Time_Stamp := To_Duration (Clock - Start_Time);
   end Move_Right;

   procedure Move_Left
     (Traveler_Id : Integer;
      Position    : in out Position_Type;
      Flag        : in out Boolean;
      Time_Stamp  : in out Duration)
   is
      New_X       : constant Integer :=
        (Position.X + Board_Width - 1) mod Board_Width;
      Old_X       : constant Integer := Position.X;
      Old_Y       : constant Integer := Position.Y;
      Occupied_By : Integer;
   begin
      Board (New_X, Position.Y).Try_Occupy (Traveler_Id, Occupied_By);
      if Occupied_By = -1 then
         Board (Old_X, Old_Y).Leave (Traveler_Id);
         Position.X := New_X;
         Flag := True;
      else
         Flag := False;
         delay Max_Delay;
         Board (New_X, Position.Y).Try_Occupy (Traveler_Id, Occupied_By);
         if Occupied_By = -1 then
            Board (Old_X, Old_Y).Leave (Traveler_Id);
            Position.X := New_X;
            Flag := True;
         end if;
      end if;
      Time_Stamp := To_Duration (Clock - Start_Time);
   end Move_Left;

   -- traces of travelers
   type Trace_Type is record
      Time_Stamp : Duration;
      Id         : Integer;
      Position   : Position_Type;
      Symbol     : Character;
   end record;

   type Trace_Array_type is array (0 .. Max_Steps) of Trace_Type;

   type Traces_Sequence_Type is record
      Last        : Integer := -1;
      Trace_Array : Trace_Array_type;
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
         & (' ', Trace.Symbol) -- print as string to avoid: '
        );
   end Print_Trace;

   procedure Print_Traces (Traces : Traces_Sequence_Type) is
   begin
      for I in 0 .. Traces.Last loop
         Print_Trace (Traces.Trace_Array (I));
      end loop;
   end Print_Traces;

   -- task Printer collects and prints reports of traces
   task Printer is
      entry Report (Traces : Traces_Sequence_Type);
   end Printer;

   task body Printer is
   begin
      for I in 1 .. Nr_Of_Travelers + Nr_Of_Wildlings loop
         -- range for TESTS !!!
         accept Report (Traces : Traces_Sequence_Type) do
            Print_Traces (Traces);
         end Report;
      end loop;
   end Printer;

   -- travelers
   type Traveler_Type is record
      Id              : Integer;
      Symbol          : Character;
      Position        : Position_Type;
      Flag            : Boolean;
      Last_Time_Stamp : Duration;
   end record;

   task type Traveler_Task_Type is
      entry Init (Id : Integer; Seed : Integer; Symbol : Character);
      entry Start;
   end Traveler_Task_Type;

   task body Traveler_Task_Type is
      G           : Generator;
      Traveler    : Traveler_Type;
      Time_Stamp  : Duration;
      Nr_of_Steps : Integer;
      Traces      : Traces_Sequence_Type;

      procedure Store_Traveler_Trace is
      begin
         Traces.Last := Traces.Last + 1;
         Traces.Trace_Array (Traces.Last) :=
           (Time_Stamp => Time_Stamp,
            Id         => Traveler.Id,
            Position   => Traveler.Position,
            Symbol     => Traveler.Symbol);
      end Store_Traveler_Trace;

      procedure Make_Step is
         N : Integer;
      begin
         N := Integer (Float'Floor (4.0 * Random (G)));
         case N is
            when 0 =>
               Move_Up
                 (Traveler.Id,
                  Traveler.Position,
                  Traveler.Flag,
                  Traveler.Last_Time_Stamp);

            when 1 =>
               Move_Down
                 (Traveler.Id,
                  Traveler.Position,
                  Traveler.Flag,
                  Traveler.Last_Time_Stamp);

            when 2 =>
               Move_Left
                 (Traveler.Id,
                  Traveler.Position,
                  Traveler.Flag,
                  Traveler.Last_Time_Stamp);

            when 3 =>
               Move_Right
                 (Traveler.Id,
                  Traveler.Position,
                  Traveler.Flag,
                  Traveler.Last_Time_Stamp);

            when others =>
               Put_Line (" ?????????????? " & Integer'Image (N));
         end case;
      end Make_Step;

   begin
      accept Init (Id : Integer; Seed : Integer; Symbol : Character) do
         Reset (G, Seed);
         Traveler.Id := Id;
         Traveler.Symbol := Symbol;
         Traveler.Flag := False;
         -- Random initial position:
         loop
            Traveler.Position :=
              (X => Integer (Float'Floor (Float (Board_Width) * Random (G))),
               Y => Integer (Float'Floor (Float (Board_Height) * Random (G))));
            declare
               Occupied_By : Integer;
            begin
               Board (Traveler.Position.X, Traveler.Position.Y).Try_Occupy
                 (Traveler.Id, Occupied_By);
               exit when Occupied_By = -1;
            end;
         end loop;
         Store_Traveler_Trace; -- store starting position
         -- Number of steps to be made by the traveler
         Nr_of_Steps :=
           Min_Steps + Integer (Float (Max_Steps - Min_Steps) * Random (G));
         -- Time_Stamp of initialization
         Time_Stamp := To_Duration (Clock - Start_Time); -- reads global clock
      end Init;

      -- wait for initialisations of the remaining tasks:
      accept Start do
         null;
      end Start;

      for Step in 0 .. Nr_of_Steps loop
         delay Min_Delay + (Max_Delay - Min_Delay) * Duration (Random (G));
         -- do action ...
         Make_Step;
         Time_Stamp := Traveler.Last_Time_Stamp;
         if not Traveler.Flag then
            Traveler.Symbol :=
              Character'Val (Character'Pos (Traveler.Symbol) + 32);
            Store_Traveler_Trace;
            exit;
         end if;
         Store_Traveler_Trace;
      end loop;
      Printer.Report (Traces);
   end Traveler_Task_Type;

   -- Modyfikacja ================================================================================================================================================

   -- wildlings
   type Wildling_Type is record
      Id              : Integer;
      Symbol          : Character;
      Position        : Position_Type;
      Flag            : Boolean;
      Last_Time_Stamp : Duration;
   end record;

   task type Wildling_Task_Type is
      entry Init (Id : Integer; Seed : Integer; Symbol : Character);
      entry Start;
   end Wildling_Task_Type;

   task body Wildling_Task_Type is
      G           : Generator;
      Wildling    : Wildling_Type;
      Time_Stamp  : Duration;
      Nr_of_Steps : Integer;
      Traces      : Traces_Sequence_Type;

      procedure Store_Wildling_Trace is
      begin
         Traces.Last := Traces.Last + 1;
         Traces.Trace_Array (Traces.Last) :=
           (Time_Stamp => Time_Stamp,
            Id         => Wildling.Id,
            Position   => Wildling.Position,
            Symbol     => Wildling.Symbol);
      end Store_Wildling_Trace;

      procedure Make_Step is
         N : Integer;
      begin
         N := Integer (Float'Floor (4.0 * Random (G)));
         case N is
            when 0 =>
               Move_Up
                 (Wildling.Id,
                  Wildling.Position,
                  Wildling.Flag,
                  Wildling.Last_Time_Stamp);

            when 1 =>
               Move_Down
                 (Wildling.Id,
                  Wildling.Position,
                  Wildling.Flag,
                  Wildling.Last_Time_Stamp);

            when 2 =>
               Move_Left
                 (Wildling.Id,
                  Wildling.Position,
                  Wildling.Flag,
                  Wildling.Last_Time_Stamp);

            when 3 =>
               Move_Right
                 (Wildling.Id,
                  Wildling.Position,
                  Wildling.Flag,
                  Wildling.Last_Time_Stamp);

            when others =>
               Put_Line (" ?????????????? " & Integer'Image (N));
         end case;
      end Make_Step;

   begin
      accept Init (Id : Integer; Seed : Integer; Symbol : Character) do
      Put_Line ("Uruchomiono zadanie Wildling");
         Reset (G, Seed);
         Wildling.Id := Id;
         Wildling.Symbol := Symbol;
         Wildling.Flag := False;
         -- Random initial position:
         loop
            Wildling.Position :=
              (X => Integer (Float'Floor (Float (Board_Width) * Random (G))),
               Y => Integer (Float'Floor (Float (Board_Height) * Random (G))));
            declare
               Occupied_By : Integer;
            begin
               Board (Wildling.Position.X, Wildling.Position.Y).Try_Occupy
                 (Wildling.Id, Occupied_By);
               exit when Occupied_By = -1;
            end;
         end loop;
         Store_Wildling_Trace; -- store starting position
         -- Number of steps to be made by the Wildling
         Nr_of_Steps :=
           Min_Steps + Integer (Float (Max_Steps - Min_Steps) * Random (G));
         -- Time_Stamp of initialization
         Time_Stamp := To_Duration (Clock - Start_Time); -- reads global clock
      end Init;

      -- wait for initialisations of the remaining tasks:
      accept Start do
         null;
      end Start;

      for Step in 0 .. Nr_of_Steps loop
         delay Min_Delay + (Max_Delay - Min_Delay) * Duration (Random (G));
         -- do action ...
         Make_Step;
         Time_Stamp := Wildling.Last_Time_Stamp;
         if not Wildling.Flag then
            Wildling.Symbol := '+';
            Store_Wildling_Trace;
            exit;
         end if;
         Store_Wildling_Trace;
      end loop;
      Printer.Report (Traces);
   end Wildling_Task_Type;

   -- Modyfikacja Koniec =========================================================================================================================================

   -- local for main task

   Travel_Tasks :
     array (0 .. Nr_Of_Travelers - 1) of Traveler_Task_Type; -- for tests
   Travel_Symbol       : Character := 'A';

   Wildling_Tasks :
     array (0 .. Nr_Of_Wildlings - 1) of Wildling_Task_Type; -- for tests
   Wildling_Symbol       : Character := '0';

begin

   -- Prit the line with the parameters needed for display script:
   Put_Line
     ("-1 "
      & Integer'Image (Nr_Of_Travelers + Nr_Of_Wildlings)
      & " "
      & Integer'Image (Board_Width)
      & " "
      & Integer'Image (Board_Height));

   -- init tarvelers tasks
   for I in Travel_Tasks'Range loop
      Travel_Tasks (I).Init
        (I, Travelers_Seeds (I + 1), Travel_Symbol);   -- `Seeds(I+1)` is ugly :-(
      Travel_Symbol := Character'Succ (Travel_Symbol);
   end loop;

   -- init wildlings tasks
   for I in Wildling_Tasks'Range loop
      Wildling_Tasks (I).Init
        (I + Nr_Of_Travelers, Wildlings_Seeds (I + 1), Wildling_Symbol);   -- `Seeds(I+1)` is ugly :-(
      Wildling_Symbol := Character'Succ (Wildling_Symbol);
   end loop;

   -- start tarvelers tasks
   for I in Travel_Tasks'Range loop
      Travel_Tasks (I).Start;
   end loop;

   -- start wildlings tasks
   for I in Wildling_Tasks'Range loop
      Wildling_Tasks (I).Start;
   end loop;

end Travelers;
