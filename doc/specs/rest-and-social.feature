Feature: Rest and conversation

  @partial
  Scenario: Resting is real and visible
    Then agents may rest between activities, or in company
    And an agent that is resting says so
    But an agent that has merely stalled is never taken to be resting

  @planned
  Scenario: Conversation while resting
    Given agents resting near each other
    Then they converse
    # cq-atw

  @partial
  Scenario: Answering chat
    When someone speaks to an agent by name
    Then that agent answers and others do not answer for it
    # cq-ttf
