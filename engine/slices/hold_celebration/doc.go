/*
Package hold_celebration holds a celebration in the Town Hall.

# Business Rules (ported from celebration.php and Automation::celebrationComplete)

 1. Village ownership.
 2. A Town Hall at level 1 or higher; a great celebration needs level 10.
 3. One celebration at a time per village.
 4. The resources are paid at once: 6400/6650/5940/1340 for a small
    celebration, 29700/33250/32000/6700 for a great one.
 5. It lasts cel.php's $sc / $gc seconds for the Town Hall's level, at the
    world's speed; when it ends the player earns 500 or 2000 culture
    points (CelebrationCompleted, which the culture_points read model
    adds).

CompleteCommand is sent by the celebration_completion processor from the
celebrations_in_progress todo list.
*/
package hold_celebration
