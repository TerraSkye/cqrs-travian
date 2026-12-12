/*
Package update_alliance_description edits an alliance's profile and
renames it.

# Business Rules

Command (ported from Alliance::updateAlliProfile, GameEngine/Alliance.php:408-424,
and Templates/Alliance/allidesc.tpl):

 1. The player needs the description permission, opt3 (Alliance.php:411,
    NO_PERMISSION; allianz.php:236 hides the option).
 2. be1 is the description shown on the overview's right column
    (allidesc.tpl:41, overview.tpl:116, legacy alidata.desc); be2 the
    notice under the details (allidesc.tpl:64, overview.tpl:110, legacy
    alidata.notice). Both are stored as submitted
    (Database::submitAlliProfile).

RenameCommand (ported from Alliance::changeAliName, Alliance.php:378-405,
and Templates/Alliance/changename.tpl):

 3. Tag and name are required (Alliance.php:383-385) and at most 15 and
    50 characters (changename.tpl:19,25).
 4. A new tag or name must be free (Alliance.php:387-389,
    Database::aExist); keeping the own one is fine.
 5. The player needs opt3 (Alliance.php:391).
 6. The legacy answered "Name or Tag changed" (Alliance.php:397).

Output: AllianceDescriptionUpdated; AllianceRenamed.
*/
package update_alliance_description
