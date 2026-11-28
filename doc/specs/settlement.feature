Feature: Choosing a settlement site

  @built
  Scenario: The clan commits, never one member
    When a site is proposed
    Then it is settled only when a majority of living members endorse it

  @built
  Scenario: News of a site travels
    Given a member has surveyed and the clan shares its news
    Then members may endorse a site without finishing a trip of their own

  @built
  Scenario: A passing monster does not rule a site out
    Given one mob was seen once near a good site
    Then the site can still be chosen

  @built
  Scenario: A lasting or repeated threat rules a site out
    Given a lingering threat, or the same kind of mob seen again nearby later
    Then no site is taken there

  @built
  Scenario: Cold country is unattractive
    Given a site beside ice or frozen ground
    Then it is rated as threatening, and nearby water does not make up for it
    But agents still explore frozen country for valuables

  @planned
  Scenario: Leaving hostile country together
    Given scouting reports show hostile terrain in every direction
    Then the clan agrees on one direction and leaves together
    # cq-7rf.7
