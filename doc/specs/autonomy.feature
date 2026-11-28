Feature: How agents decide and fail

  @partial
  Scenario: Reasoning chooses what, skills choose how
    Then the language model reasons and proposes a sequence of intents
    And deterministic skills carry each intent out
    And hard-coded rules do not cut off the model's judgement
    # cq-4yd

  @partial
  Scenario: Failures are loud
    Given an agent is stuck
    Then it is reported plainly, at any hour
    And nothing rescues it in a way that hides the fault
    # cq-dun: an agent stuck in an emergency is not yet reported
