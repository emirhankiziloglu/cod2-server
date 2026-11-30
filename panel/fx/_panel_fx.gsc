// Hit feedback and kill callouts for the stock game types.
//
// Installed by the web panel together with small hooks in the stock game
// type scripts. Uses only shaders and sounds every CoD2 client already
// loads in multiplayer, so players need no download. Each effect checks its
// cvar on every event, so the panel can switch it on or off mid-match:
//   panel_fx_hits      coloured hitmarkers + headshot sound
//   panel_fx_announce  HEADSHOT / multi kill / kill streak / first blood

init()
{
	level.panelfx_firstblood = false;
	level thread onPlayerConnect();
}

onPlayerConnect()
{
	for(;;)
	{
		level waittill("connecting", player);
		player resetCounters();
	}
}

resetCounters()
{
	self.panelfx_streak = 0;
	self.panelfx_multi = 0;
	self.panelfx_lastkill = -100000;
}

isHeadshot(sHitLoc, sMeansOfDeath)
{
	if(sMeansOfDeath == "MOD_HEAD_SHOT")
		return true;
	if(sMeansOfDeath != "MOD_PISTOL_BULLET" && sMeansOfDeath != "MOD_RIFLE_BULLET")
		return false;
	if(sHitLoc == "head" || sHitLoc == "helmet")
		return true;
	return false;
}

// Replaces the stock updateDamageFeedback call. self = attacker.
// Runs after the damage was applied, so a killing blow already left the
// victim in the "dead" session state.
damageFeedback(victim, sHitLoc, sMeansOfDeath)
{
	if(!isPlayer(self) || !isDefined(self.hud_damagefeedback))
		return;

	if(getCvarInt("panel_fx_hits") != 1)
	{
		// switched off mid-match: undo our styling, then do exactly stock
		self.hud_damagefeedback.x = -12;
		self.hud_damagefeedback.y = -12;
		self.hud_damagefeedback.color = (1, 1, 1);
		self.hud_damagefeedback setShader("damage_feedback", 24, 24);
		self maps\mp\gametypes\_damagefeedback::updateDamageFeedback();
		return;
	}

	headshot = isHeadshot(sHitLoc, sMeansOfDeath);
	killed = false;
	if(isPlayer(victim) && victim.sessionstate == "dead")
		killed = true;

	size = 24;
	color = (1, 1, 1);
	if(killed)
	{
		size = 36;
		color = (1, 0.2, 0.15);
	}
	else if(headshot)
	{
		size = 30;
		color = (1, 0.2, 0.15);
	}

	hud = self.hud_damagefeedback;
	hud.x = 0 - size / 2;
	hud.y = 0 - size / 2;
	hud.color = color;
	hud setShader("damage_feedback", size, size);
	hud.alpha = 1;
	hud fadeOverTime(1);
	hud.alpha = 0;

	self playLocalSound("MP_hit_alert");
	if(headshot)
		self playLocalSound("bullet_impact_headshot");
}

// Called right after the stock obituary. sMeansOfDeath is already
// MOD_HEAD_SHOT for head kills at that point.
onPlayerKilled(victim, attacker, sMeansOfDeath)
{
	if(!isPlayer(victim))
		return;

	ended = 0;
	if(isDefined(victim.panelfx_streak))
		ended = victim.panelfx_streak;
	victim resetCounters();

	if(!isPlayer(attacker) || attacker == victim)
		return;
	if(getCvar("g_gametype") != "dm" && isDefined(attacker.pers["team"]) && isDefined(victim.pers["team"]) && attacker.pers["team"] == victim.pers["team"])
		return;

	if(!isDefined(attacker.panelfx_streak))
		attacker resetCounters();
	now = getTime();
	if(now - attacker.panelfx_lastkill <= 4000)
		attacker.panelfx_multi++;
	else
		attacker.panelfx_multi = 1;
	attacker.panelfx_lastkill = now;
	attacker.panelfx_streak++;

	if(getCvarInt("panel_fx_announce") != 1)
		return;

	if(!level.panelfx_firstblood)
	{
		level.panelfx_firstblood = true;
		iprintln(attacker.name + "^7 drew ^1first blood");
	}

	if(ended >= 5)
		iprintln(attacker.name + "^7 ended " + victim.name + "^7's ^3" + ended + "^7 kill streak");

	multi = "";
	if(attacker.panelfx_multi == 2)
		multi = "DOUBLE KILL";
	else if(attacker.panelfx_multi == 3)
		multi = "TRIPLE KILL";
	else if(attacker.panelfx_multi >= 4)
		multi = "MULTI KILL";

	text = "";
	if(multi != "")
		text = "^3" + multi;
	if(sMeansOfDeath == "MOD_HEAD_SHOT")
	{
		if(text == "")
			text = "^1HEADSHOT";
		else
			text = text + " ^7+ ^1HEADSHOT";
	}
	if(text != "")
		attacker iprintlnbold(text);

	if(attacker.panelfx_multi >= 3)
		iprintln(attacker.name + "^7: ^3" + multi);

	streak = attacker.panelfx_streak;
	if(streak >= 5 && streak % 5 == 0)
	{
		iprintln(attacker.name + "^7 is on a ^3" + streak + "^7 kill streak");
		attacker iprintlnbold("^3" + streak + " KILL STREAK");
	}
}
