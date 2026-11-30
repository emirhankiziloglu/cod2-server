// Hit feedback, kill callouts and end-of-match awards for the stock game
// types.
//
// Installed by the web panel together with small hooks in the stock game
// type scripts. Uses only shaders and sounds every CoD2 client already
// loads in multiplayer, so players need no download. Each part checks its
// cvar on every event, so the panel can switch it on or off mid-match:
//   panel_fx_hits      coloured hitmarkers + headshot sound
//   panel_fx_announce  small callouts under the crosshair + kill feed lines
//   panel_fx_awards    awards panel when the match ends

init()
{
	level.panelfx_firstblood = false;

	// match id: game[] survives S&D round restarts but not a new map
	if(!isDefined(game["pfx_id"]))
		game["pfx_id"] = getTime() + randomInt(100000);

	level.pfx = [];
	level.pfx["headshot"] = &"HEADSHOT";
	level.pfx["double"] = &"DOUBLE KILL";
	level.pfx["triple"] = &"TRIPLE KILL";
	level.pfx["multi"] = &"MULTI KILL";
	level.pfx["firstblood"] = &"FIRST BLOOD";
	level.pfx["streak5"] = &"5 KILL STREAK";
	level.pfx["streak10"] = &"10 KILL STREAK";
	level.pfx["streak15"] = &"15 KILL STREAK";
	level.pfx["streak20"] = &"20 KILL STREAK";
	level.pfx["streak25"] = &"25 KILL STREAK";
	level.pfx["streak30"] = &"30 KILL STREAK";
	level.pfx["awards"] = &"MATCH AWARDS";
	level.pfx["mvp"] = &"MVP";
	level.pfx["kills"] = &"MOST KILLS";
	level.pfx["headshots"] = &"MOST HEADSHOTS";
	level.pfx["streak"] = &"LONGEST STREAK";
	level.pfx["deaths"] = &"MOST DEATHS";
	keys = getArrayKeys(level.pfx);
	for(i = 0; i < keys.size; i++)
		precacheString(level.pfx[keys[i]]);

	teamLooks();
	level thread onPlayerConnect();
}

// ---------------------------------------------------------------- team looks
// The stock scripts assume a German Axis in many places (the team menu
// name, asserts), so game["axis"] stays "german" for all game logic. A map
// script patched by the panel sets game["panel_axis"] to the nation the
// Axis side should look and sound like, and the panel's patched stock
// scripts ask axisLook() / axisPistol() / axisVoice() for asset names.
// This function swaps the rest: models, icons and scoreboard. A side named
// "turkish" uses American gear (as the Turkish Brigade did in Korea) under
// its own name and colour.

axisLook()
{
	if(isDefined(game["panel_axis"]))
		return game["panel_axis"];
	return "german";
}

axisPistol()
{
	switch(axisLook())
	{
	case "american":
		return "colt_mp";
	case "british":
		return "webley_mp";
	case "russian":
		return "TT30_mp";
	}
	return "luger_mp";
}

axisVoice()
{
	switch(axisLook())
	{
	case "american":
		return "US";
	case "british":
		return "UK";
	case "russian":
		return "RU";
	}
	return "GE";
}

// Runs inside StartGameType after _teams, _weapons, _scoreboard and
// _hud_teamscore have initialised (so it can override them) and in the
// same frame (so it may still precache).
teamLooks()
{
	look = axisLook();
	if(look != "german")
	{
		env = "";
		if(isDefined(game["german_soldiertype"]))
			env = game["german_soldiertype"];
		switch(look)
		{
		case "american":
			mptype\american_normandy::precache();
			game["axis_model"] = mptype\american_normandy::main;
			break;
		case "british":
			if(env == "africa")
			{
				mptype\british_africa::precache();
				game["axis_model"] = mptype\british_africa::main;
			}
			else
			{
				mptype\british_normandy::precache();
				game["axis_model"] = mptype\british_normandy::main;
			}
			break;
		case "russian":
			if(env == "winterdark")
			{
				mptype\russian_padded::precache();
				game["axis_model"] = mptype\russian_padded::main;
			}
			else
			{
				mptype\russian_coat::precache();
				game["axis_model"] = mptype\russian_coat::main;
			}
			break;
		}
		precacheWeaponsOf(look);
		game["hudicon_axis"] = "hudicon_" + look;
		precacheShader(game["hudicon_axis"]);
		precacheHeadIcon("headicon_" + look);
		precacheShader("mpflag_" + look);
		setCvar("g_ScoresBanner_Axis", "mpflag_" + look);
		setTeamName("Axis", look);
		level thread lateAxisLook(look);
	}
	if(isDefined(game["panel_axis_name"]) && game["panel_axis_name"] == "turkish")
		setTeamName("Axis", "turkish");
	if(isDefined(game["panel_allies_name"]) && game["panel_allies_name"] == "turkish")
		setTeamName("Allies", "turkish");
}

// _friendicons initialises after us, so its head icon is replaced at the
// end of this frame, before anyone spawns.
lateAxisLook(look)
{
	waittillframeend;
	game["headicon_axis"] = "headicon_" + look;
}

// _weapons only precaches the allied nation's arsenal.
precacheWeaponsOf(look)
{
	w = [];
	switch(look)
	{
	case "american":
		w[w.size] = "colt_mp";
		w[w.size] = "m1carbine_mp";
		w[w.size] = "m1garand_mp";
		w[w.size] = "thompson_mp";
		w[w.size] = "bar_mp";
		w[w.size] = "springfield_mp";
		w[w.size] = "greasegun_mp";
		break;
	case "british":
		w[w.size] = "webley_mp";
		w[w.size] = "enfield_mp";
		w[w.size] = "sten_mp";
		w[w.size] = "bren_mp";
		w[w.size] = "enfield_scope_mp";
		w[w.size] = "m1garand_mp";
		w[w.size] = "thompson_mp";
		break;
	case "russian":
		w[w.size] = "TT30_mp";
		w[w.size] = "mosin_nagant_mp";
		w[w.size] = "SVT40_mp";
		w[w.size] = "PPS42_mp";
		w[w.size] = "ppsh_mp";
		w[w.size] = "mosin_nagant_sniper_mp";
		break;
	}
	w[w.size] = "frag_grenade_" + look + "_mp";
	w[w.size] = "smoke_grenade_" + look + "_mp";
	w[w.size] = "shotgun_mp";
	for(i = 0; i < w.size; i++)
		precacheItem(w[i]);
}

setTeamName(side, nation)
{
	switch(nation)
	{
	case "american":
		setCvar("g_TeamName_" + side, &"MPUI_AMERICAN");
		setCvar("g_TeamColor_" + side, ".25 .75 .25");
		break;
	case "british":
		setCvar("g_TeamName_" + side, &"MPUI_BRITISH");
		setCvar("g_TeamColor_" + side, ".25 .25 .75");
		break;
	case "russian":
		setCvar("g_TeamName_" + side, &"MPUI_RUSSIAN");
		setCvar("g_TeamColor_" + side, ".75 .25 .25");
		break;
	case "turkish":
		setCvar("g_TeamName_" + side, "TURKIYE");
		setCvar("g_TeamColor_" + side, ".9 .1 .15");
		setCvar("g_ScoresBanner_" + side, "mpflag_spectator");
		break;
	}
}

onPlayerConnect()
{
	for(;;)
	{
		level waittill("connecting", player);
		player resetCounters();
		player.panelfx_line1 = player newCallout(44, 1.2);
		player.panelfx_line2 = player newCallout(60, 0.9);
	}
}

newCallout(y, scale)
{
	h = newClientHudElem(self);
	h.horzAlign = "center";
	h.vertAlign = "middle";
	h.alignX = "center";
	h.alignY = "middle";
	h.x = 0;
	h.y = y;
	h.font = "default";
	h.fontScale = scale;
	h.alpha = 0;
	h.sort = 10;
	h.archived = false;
	return h;
}

resetCounters()
{
	self.panelfx_streak = 0;
	self.panelfx_multi = 0;
	self.panelfx_lastkill = -100000;
}

// ---------------------------------------------------------------- stats
// Kept in pers so they survive S&D rounds; pfx_id ties them to this match.

stat(name)
{
	if(!isDefined(self.pers["pfx_id"]) || self.pers["pfx_id"] != game["pfx_id"])
	{
		self.pers["pfx_id"] = game["pfx_id"];
		self.pers["pfx_kills"] = 0;
		self.pers["pfx_deaths"] = 0;
		self.pers["pfx_headshots"] = 0;
		self.pers["pfx_streak"] = 0;
	}
	return self.pers["pfx_" + name];
}

addStat(name, n)
{
	v = self stat(name);
	self.pers["pfx_" + name] = v + n;
}

maxStat(name, v)
{
	if(v > self stat(name))
		self.pers["pfx_" + name] = v;
}

// ---------------------------------------------------------------- hits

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

// ---------------------------------------------------------------- kills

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
	victim addStat("deaths", 1);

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

	headshot = (sMeansOfDeath == "MOD_HEAD_SHOT");
	attacker addStat("kills", 1);
	if(headshot)
		attacker addStat("headshots", 1);
	attacker maxStat("streak", attacker.panelfx_streak);

	if(getCvarInt("panel_fx_announce") != 1)
		return;

	firstblood = false;
	if(!level.panelfx_firstblood)
	{
		level.panelfx_firstblood = true;
		firstblood = true;
		iprintln(attacker.name + "^7 drew ^1first blood");
	}
	if(ended >= 5)
		iprintln(attacker.name + "^7 ended " + victim.name + "^7's ^3" + ended + "^7 kill streak");

	streak = attacker.panelfx_streak;
	streakText = undefined;
	if(streak >= 5 && streak % 5 == 0)
	{
		iprintln(attacker.name + "^7 is on a ^3" + streak + "^7 kill streak");
		if(streak <= 30)
			streakText = level.pfx["streak" + streak];
	}

	multi = attacker.panelfx_multi;
	if(multi >= 3)
		iprintln(attacker.name + "^7 got a ^3multi kill");

	// Small two-line callout under the crosshair, most notable first.
	t1 = undefined;
	t2 = undefined;
	c1 = (1, 1, 1);
	if(multi == 2)
	{
		t1 = level.pfx["double"];
		c1 = (1, 0.8, 0.3);
	}
	else if(multi == 3)
	{
		t1 = level.pfx["triple"];
		c1 = (1, 0.8, 0.3);
	}
	else if(multi >= 4)
	{
		t1 = level.pfx["multi"];
		c1 = (1, 0.8, 0.3);
	}
	if(headshot)
	{
		if(!isDefined(t1))
		{
			t1 = level.pfx["headshot"];
			c1 = (1, 0.38, 0.32);
		}
		else
			t2 = level.pfx["headshot"];
	}
	if(isDefined(streakText))
	{
		if(!isDefined(t1))
		{
			t1 = streakText;
			c1 = (0.55, 0.8, 1);
		}
		else if(!isDefined(t2))
			t2 = streakText;
	}
	if(firstblood)
	{
		if(!isDefined(t1))
		{
			t1 = level.pfx["firstblood"];
			c1 = (1, 0.38, 0.32);
		}
		else if(!isDefined(t2))
			t2 = level.pfx["firstblood"];
	}
	if(isDefined(t1))
		attacker thread showCallout(t1, c1, t2);
}

showCallout(t1, c1, t2)
{
	self notify("panelfx_callout");
	self endon("panelfx_callout");
	self endon("disconnect");
	if(!isDefined(self.panelfx_line1))
		return;

	l1 = self.panelfx_line1;
	l2 = self.panelfx_line2;
	l1 setText(t1);
	l1.color = c1;
	l1.y = 50;
	l1.alpha = 1;
	l1 moveOverTime(0.12);
	l1.y = 44;
	if(isDefined(t2))
	{
		l2 setText(t2);
		l2.color = (0.92, 0.92, 0.92);
		l2.alpha = 1;
	}
	else
		l2.alpha = 0;

	wait 1.5;
	l1 fadeOverTime(0.4);
	l1.alpha = 0;
	l2 fadeOverTime(0.4);
	l2.alpha = 0;
}

// ---------------------------------------------------------------- awards

// Hooked at the start of the stock endMap(); the intermission that follows
// lasts about 10 seconds, so the panel is shown for all of it.
onMatchEnd()
{
	if(getCvarInt("panel_fx_awards") != 1)
		return;

	players = getentarray("player", "classname");
	rows = [];
	rows[rows.size] = bestOf(players, "score", "mvp");
	rows[rows.size] = bestOf(players, "kills", "kills");
	rows[rows.size] = bestOf(players, "headshots", "headshots");
	rows[rows.size] = bestOf(players, "streak", "streak");
	rows[rows.size] = bestOf(players, "deaths", "deaths");

	shown = [];
	for(i = 0; i < rows.size; i++)
		if(isDefined(rows[i]))
			shown[shown.size] = rows[i];
	if(shown.size == 0)
		return;

	// bottom-centre block, clear of the scoreboard
	base = -40 - shown.size * 16;
	head = newAwardText(0, base - 22, "center", 1.0);
	head setText(level.pfx["awards"]);
	head.color = (1, 0.8, 0.3);
	for(i = 0; i < shown.size; i++)
	{
		y = base + i * 16;
		t = newAwardText(-14, y, "right", 0.9);
		t setText(level.pfx[shown[i]["title"]]);
		t.color = (0.75, 0.75, 0.75);
		v = newAwardText(0, y, "center", 0.9);
		v setValue(shown[i]["value"]);
		v.color = (1, 0.8, 0.3);
		n = newAwardText(14, y, "left", 0.9);
		n setPlayerNameString(shown[i]["player"]);
	}
}

newAwardText(x, y, align, scale)
{
	h = newHudElem();
	h.horzAlign = "center";
	h.vertAlign = "bottom";
	h.alignX = align;
	h.alignY = "middle";
	h.x = x;
	h.y = y;
	h.font = "default";
	h.fontScale = scale;
	h.sort = 20;
	h.archived = false;
	h.alpha = 1;
	return h;
}

bestOf(players, key, title)
{
	best = undefined;
	bestValue = 0;
	for(i = 0; i < players.size; i++)
	{
		p = players[i];
		if(!isDefined(p.pers["team"]) || p.pers["team"] == "spectator")
			continue;
		if(key == "score")
		{
			v = 0;
			if(isDefined(p.score))
				v = p.score;
		}
		else
			v = p stat(key);
		if(v > bestValue)
		{
			best = p;
			bestValue = v;
		}
	}
	if(!isDefined(best))
		return undefined;
	row = [];
	row["player"] = best;
	row["value"] = bestValue;
	row["title"] = title;
	return row;
}
