/*
Package change_member_role assigns a member a position and rights.

# Business Rules (ported from Alliance::changeUserPermissions, GameEngine/Alliance.php:427-451,
Templates/Alliance/assignpos.tpl and changepos.tpl)

 1. The player needs the assign-position permission, opt1 (Alliance.php:
    431, NO_PERMISSION; allianz.php:223 hides the option).
 2. The member must belong to the alliance (Alliance.php:432,
    USER_NOT_IN_YOUR_ALLY).
 3. Not oneself (Alliance.php:433, CANT_EDIT_YOUR_PERMISSIONS; the form
    omits the player, assignpos.tpl:27).
 4. Not the leader (Alliance.php:434, CANT_EDIT_LEADER_PERMISSIONS;
    assignpos.tpl:27 omits the alliance owner).
 5. The position (a_titel, at most 50 characters, changepos.tpl:40) and
    the seven rights e1..e7 are stored (Alliance.php:437,
    Database::updateAlliPermissions): opt1 assign to position, opt2 kick,
    opt3 change description, opt4 invite, opt5 manage forums, opt6
    diplomacy, opt7 IGMs to every member. opt8 is not on the form.
 6. The legacy answered "Permissions updated" (Alliance.php:440); an
    unchanged form emits nothing.

Output: AllianceRoleChanged.
*/
package change_member_role
