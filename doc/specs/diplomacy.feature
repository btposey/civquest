Feature: Diplomacy and trade caravans
  How clans regard one another, the treaties between them and the caravans that trade. Recorded
  from code that no play ever reached, before its removal (2026-11-28); to be built again as
  agent activities.

  @planned
  Scenario Outline: A clan's standing follows its affinity
    Given affinity between two clans runs from -100 to 100
    When it is <affinity>
    Then they are <standing>

    Examples:
      | affinity        | standing   |
      | 60 or more      | allied     |
      | 20 to under 60  | friendly   |
      | -20 to under 20 | neutral    |
      | -60 to under -20| suspicious |
      | above -90, below -60 | hostile |
      | -90 or less     | at war     |

  @planned
  Scenario: Treaties
    Then two clans may agree non-aggression, free trade, a defensive pact or mutual defence
    And a treaty lasts for an agreed time and then lapses

  @planned
  Scenario: When a caravan is worth sending
    Given a good has been in surplus (more than 32 spare) for ten game days
    And a partner clan holds fewer than 10 of it
    And affinity with that clan is -20 or better
    Then a caravan master may form an expedition

  @planned
  Scenario: Travelling together
    Given an expedition is formed
    Then guards join it and pack animals (mule, donkey or llama) are led and loaded
    And it travels only along an unbroken paved road to the partner's tavern or market
    And with no such road it does not set out

  @planned
  Scenario: Trading
    When the caravan arrives
    Then goods are bartered in conversation and news is exchanged
    And a successful trade raises affinity on both sides, by 10 unless the talk decides otherwise
    But a refused trade sends the caravan home without penalty

  @planned
  Scenario: Coming home
    Given a returning caravan
    Then the goods go into the clan's store, the animals are tied up
    And the journey is entered in the clan's trade record

  @partial
  Scenario: Other clans inform an agent's thinking
    When an agent reflects on what to do
    Then it takes the clan's standing with others and its treaties into account
    # Read when System 2 contemplates; nothing in play writes diplomacy yet.
