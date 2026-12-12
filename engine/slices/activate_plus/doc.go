/*
Package activate_plus activates a Plus menu feature for gold.

# Business Rules (ported from Templates/Plus/3.tpl, 8.tpl and 9.tpl-12.tpl)

 1. The features and their prices: the Plus account for 10 gold
    (3.tpl:87, 8.tpl:3), +25% production of lumber, clay, iron or crop for
    5 gold each (3.tpl:154, 222, 292, 360; 9.tpl:3).
 2. Each activation lasts PLUS_TIME or PLUS_PRODUCTION seconds, 7 days by
    the installer's default (install/templates/config.tpl:534, 549), in
    real time whatever the world's speed: 8.tpl:10-12 and 9.tpl:10-12 add
    the constant to time() unscaled, unlike build times.
 3. A feature still running is extended from its end; an expired one
    starts now (9.tpl:9-13 for the bonuses; 8.tpl:9-13 for the Plus
    account tests plus == 0, which 3.tpl:57-60 resets on expiry). The menu shows "Activate" or "Extend" accordingly
    (3.tpl:95-100).
 4. Too little gold refuses the activation (8.tpl:8, 9.tpl:8).
 5. Sitters could not activate anything (8.tpl:6); this port has no
    sitters.

The command lives on the player's stream: the activations are the
player's, not a village's. The gold balance is side-loaded from the
gold_balance read model because spends on village streams (finishing
constructions, NPC trades) never reach this stream. The emitted
PlusAccountActivated feeds the plus_features read model, which the
economy's production will consult for the bonuses (see
gold_balance/INTEGRATION.md).
*/
package activate_plus
