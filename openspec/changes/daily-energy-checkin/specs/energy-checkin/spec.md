## Purpose

Lets the user log a daily mental-energy and physical-energy rating via the bot, and keeps a running visual record of both in a Google Sheet the user can review or chart later.

## ADDED Requirements

### Requirement: Daily energy check-in prompt
The system SHALL send each user a daily prompt, at a per-user configurable local time independent of the morning and Sunday reminder times, asking them to rate today's mental energy and today's physical energy, unless both are already answered for that day.

#### Scenario: Daily prompt fires at the configured time
- **WHEN** the current local time for a user matches their configured energy check-in time
- **THEN** the bot sends that user a message prompting them to rate mental energy first

#### Scenario: Today's check-in is already completed
- **WHEN** the check-in time comes and the user has already answered both questions for today
- **THEN** the system does not send the daily prompt

#### Scenario: Today's check-in is cancelled or unfinished
- **WHEN** the check-in time comes and today's check-in was cancelled or only one question was answered
- **THEN** the system sends the daily prompt

#### Scenario: User has not configured a check-in time
- **WHEN** a user has no energy check-in time set
- **THEN** the system does not send them a daily energy prompt

### Requirement: Five-option rating scale
The system SHALL present exactly five mutually exclusive choices for each of mental energy and physical energy: Super Tired, Tired, A Bit Tired, Rested, Great.

#### Scenario: User picks a mental energy rating
- **WHEN** the user is shown the mental energy prompt
- **THEN** the bot offers exactly the five options Super Tired, Tired, A Bit Tired, Rested, Great as selectable choices, and selecting one records exactly that rating for mental energy

#### Scenario: User picks a physical energy rating
- **WHEN** the user is shown the physical energy prompt
- **THEN** the bot offers exactly the five options Super Tired, Tired, A Bit Tired, Rested, Great as selectable choices, and selecting one records exactly that rating for physical energy

### Requirement: Both ratings required per day, asked sequentially
The system SHALL ask for mental energy and physical energy as two sequential questions within the same daily check-in, and SHALL treat the check-in as complete only once both have been answered for that day.

#### Scenario: Mental energy answered, physical energy still pending
- **WHEN** the user has answered the mental energy question for today but not yet the physical energy question
- **THEN** the system does not yet write any record to the spreadsheet for today, and a subsequent interaction (or the next day's prompt sequence) still expects the physical energy answer for today if the user provides it before the next check-in

#### Scenario: Both ratings answered
- **WHEN** the user answers both the mental energy and physical energy questions for today
- **THEN** the system writes both ratings to the spreadsheet for today's date

### Requirement: Unanswered check-ins are dropped, not carried forward
The system SHALL NOT backfill, re-prompt mid-day, or roll over an unanswered check-in from a previous day once the next day's check-in begins.

#### Scenario: User ignores yesterday's prompt entirely
- **WHEN** the user never responded to yesterday's energy prompt and today's check-in time arrives
- **THEN** the system sends today's prompt as normal and does not ask about yesterday, and yesterday's spreadsheet cells for that user remain blank

### Requirement: Results stored as color-coded cells in Google Sheets
The system SHALL record each completed day in the "energy check-in" tab by filling one cell in the mental block and one in the physical block, using a fixed 5-step color scale: Super Tired = red, Tired = orange, A Bit Tired = yellow, Rested = green, Great = cyan.

#### Scenario: Writing a completed day's ratings
- **WHEN** both ratings for a given day are recorded
- **THEN** the cells for that day's column and week's row in the mental and physical blocks are filled with the colors matching the ratings

#### Scenario: Sheet write fails
- **WHEN** the system cannot write to the Google Sheet
- **THEN** the answers stay in the local database and the system retries until the write succeeds

#### Scenario: Request without a valid token
- **WHEN** the script receives an energy request with a missing or wrong token
- **THEN** it rejects the request and does not change the sheet

### Requirement: Sheet layout
The tab SHALL contain two blocks with Monday–Sunday columns, mental on the left and physical on the right, and one row per calendar week (Monday–Sunday), labeled with its day range, month and year (e.g. "2–8 Mar 2026", "30 Mar – 5 Apr 2026").

#### Scenario: New week begins
- **WHEN** a check-in is recorded for a week that does not yet have a row
- **THEN** the system appends a row with that week's label before filling the cells

#### Scenario: Same day numbers in different months
- **WHEN** check-ins are recorded for 2–8 February and 2–8 March of the same year
- **THEN** they are written to two different rows

### Requirement: Weekly review is unaffected
The script SHALL keep handling weekly review submissions and reads as before.

#### Scenario: Weekly review form is submitted
- **WHEN** the script receives a request that is not an energy check-in
- **THEN** it appends a weekly review row exactly as it did before

### Requirement: Configurable check-in time in settings
The system SHALL let the user view and change their energy check-in time through the existing settings interface, alongside timezone, morning time, and Sunday time.

#### Scenario: User views settings
- **WHEN** the user opens settings
- **THEN** the displayed settings include the current energy check-in time (or an indication that it is not set)

#### Scenario: User sets a new check-in time
- **WHEN** the user submits a new valid time for the energy check-in slot
- **THEN** the system updates the stored time and the next check-in fires at the new time in the user's timezone

#### Scenario: User switches the check-in off
- **WHEN** the user sends `off` for the energy check-in time
- **THEN** the system stops sending the daily energy prompt

### Requirement: Check-in on demand
The system SHALL let the user start today's check-in at any time, whether or not a check-in time is set.

#### Scenario: User taps the energy button
- **WHEN** the user taps 🔋 Energy or sends `/energy`
- **THEN** the bot asks today's mental and physical energy questions

#### Scenario: User checks in twice on the same day
- **WHEN** the user completes a second check-in for the same date
- **THEN** its ratings replace the earlier ones in the database and the sheet

### Requirement: Check-in can be cancelled
The system SHALL offer a cancel button with both questions. Answers SHALL be stored only after both questions are answered.

#### Scenario: User cancels a check-in
- **WHEN** the user taps ✖️ Cancel on either question
- **THEN** the questions are closed, nothing from this check-in is stored, and answers completed earlier that day stay unchanged

### Requirement: Reminders can be switched off
The system SHALL let the user switch off the morning and Sunday reminders in settings by sending `off`.

#### Scenario: Sunday ping is off
- **WHEN** the Sunday ping is off and Sunday 18:00 comes
- **THEN** presets are applied for the next week and no message is sent
