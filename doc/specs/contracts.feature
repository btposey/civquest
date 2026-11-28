Feature: Sharecropping contracts
  An agent tends a player's farmland for a share of the crop. Recorded from existing code
  (2026-11-28); to be built again as agent activities.

  @partial
  Scenario: Offering to tend a field
    Given an agent surveys farmland a player owns, with a chest for the player's share
    Then it offers, in chat, to tend it for half the crop
    # The offer and the reply are wired up; the field work below has never run in play.

  @partial
  Scenario: The player decides
    When the player agrees
    Then a contract is recorded and the agent confirms it
    But without agreement there is no contract

  @planned
  Scenario: Daily field work
    Given an active contract
    Then the agent harvests only fully grown crops inside the agreed field
    And replants each one

  @planned
  Scenario: Splitting the crop
    Then each kind of item is split in half
    And an odd one goes to the player
    And the player's half goes to their chest, the rest to the clan's store

  @planned
  Scenario: A contract outlives its tenant
    Given the contracted agent dies
    Then another agent of the clan can take the contract over

  @planned
  Scenario: A contract has a life
    Then it is proposed, active, fulfilled, ended, broken or expired
    And the shares agreed always add up to the whole crop
