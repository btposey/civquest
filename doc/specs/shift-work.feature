Feature: Shift work and the night watch
  Guards and night watches are shift workers. # ADR-018

  @built
  Scenario: No guards in a young settlement
    Given professions are not yet open
    Then no agent keeps a night watch
    # No settlement seen in play testing is large enough to support guards.

  @partial
  Scenario: An agent configured as a guard waits for professions
    Given professions are not yet open
    When an agent is configured as a guard
    Then it keeps the same day and night as everyone else
    # It does no watch rounds today, but may still sleep by day.

  @planned
  Scenario: A night watch's day
    Given a settlement that supports guards
    Then a guard sleeps during the morning
    And comes out in the afternoon to craft and socialize
    And then starts the night shift, keeping watch until morning

  @planned
  Scenario: Evening gathering
    Given day workers and night watch are awake in the evening
    Then they gather together and share news before the night shift starts

  @to-confirm
  Scenario: Habits of the old daily schedule
    # In the retired scheduler, never used in play; confirm which are wanted.
    Then guards off watch tend weapons and make ammunition before and after the night shift
    And agents sleep through a thunderstorm
    And an agent keeping a player company camps with them at night
    And an agent whose work cannot be done takes up its spare-time interest

  @to-confirm
  Scenario: When the night watch wakes
    # ADR-018 has the watch asleep from midday into late afternoon (2000-10000),
    # waking about an hour before the gathering. The description above has them asleep
    # in the morning and up in the afternoon. The ADR should follow the decision.
    Then the sleeping hours of the watch are agreed
