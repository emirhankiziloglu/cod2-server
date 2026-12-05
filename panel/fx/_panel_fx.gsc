// Hit feedback, kill callouts, match stats, awards and fun modes for the
// stock game types.
//
// Installed by the web panel together with small hooks in the stock game
// type scripts. Uses only shaders, sounds and weapons every CoD2 client
// already has, so players need no download. Cvars set by the panel:
//   panel_fx_hits      coloured hitmarkers + headshot sound          (live)
//   panel_fx_announce  callouts under the crosshair + kill feed      (live)
//   panel_fx_stats     own match stats on the TAB scoreboard         (live)
//   panel_fx_awards    awards on the end-of-match scoreboard         (live)
//   panel_fun          gungame / headshots / pistols / snipers       (map load)
//   panel_quiet_ambient stop the map's ambient loop (footsteps)      (map load)
//   panel_snd44        ask clients for 44 kHz sound (next game start) (on spawn)
//   panel_sprint       hold the hold-breath key while running forward  (live)
//   panel_sprint_pct / panel_sprint_time  sprint speed-up and stamina (live)
//
// The TAB scoreboard and the end-of-match screen show the client cvar
// cg_objectiveText (the game type's objective line). Script HUD elements
// are not drawn during intermission, so stats and awards go there.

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
	level.pfx["assist"] = &"ASSIST";
	level.pfx["carrier"] = &"FLAG CARRIER DOWN";
	level.pfx["taken"] = &"FLAG TAKEN";
	level.pfx["captured"] = &"FLAG CAPTURED";
	level.pfx["returned"] = &"FLAG RETURNED";
	level.pfx["levelup"] = &"LEVEL UP";
	level.pfx["fun_gungame"] = &"GUN GAME";
	level.pfx["fun_headshots"] = &"HEADSHOTS ONLY";
	level.pfx["fun_pistols"] = &"PISTOLS ONLY";
	level.pfx["fun_snipers"] = &"SNIPERS ONLY";
	keys = getArrayKeys(level.pfx);
	for(i = 0; i < keys.size; i++)
		precacheString(level.pfx[keys[i]]);
	precacheShader("white");    // sprint stamina bar

	// Fun mode is fixed for the whole map: gun game needs its weapons
	// precached during this first frame.
	level.pfx_fun = getCvar("panel_fun");
	if(level.pfx_fun != "gungame" && level.pfx_fun != "headshots" && level.pfx_fun != "pistols" && level.pfx_fun != "snipers")
		level.pfx_fun = "";
	if(level.pfx_fun == "gungame")
	{
		// Every stock CoD2 MP gun, all four nations: machine guns and
		// SMGs first, then rifles, scoped rifles, pistols last.
		g = [];
		g[g.size] = "mp44_mp";
		g[g.size] = "bar_mp";
		g[g.size] = "bren_mp";
		g[g.size] = "ppsh_mp";
		g[g.size] = "thompson_mp";
		g[g.size] = "mp40_mp";
		g[g.size] = "PPS42_mp";
		g[g.size] = "sten_mp";
		g[g.size] = "greasegun_mp";
		g[g.size] = "shotgun_mp";
		g[g.size] = "m1carbine_mp";
		g[g.size] = "m1garand_mp";
		g[g.size] = "g43_mp";
		g[g.size] = "SVT40_mp";
		g[g.size] = "kar98k_mp";
		g[g.size] = "mosin_nagant_mp";
		g[g.size] = "enfield_mp";
		g[g.size] = "springfield_mp";
		g[g.size] = "kar98k_sniper_mp";
		g[g.size] = "mosin_nagant_sniper_mp";
		g[g.size] = "enfield_scope_mp";
		g[g.size] = "colt_mp";
		g[g.size] = "webley_mp";
		g[g.size] = "TT30_mp";
		g[g.size] = "luger_mp";
		level.pfx_gg = g;
		for(i = 0; i < g.size; i++)
			precacheItem(g[i]);
	}

	teamLooks();

	// The map script started its ambient loop (wind, distant battle);
	// without it footsteps stand out much more.
	if(getCvarInt("panel_quiet_ambient") == 1)
		ambientStop(0);

	level thread onPlayerConnect();
}

// ---------------------------------------------------------------- team looks
// The stock scripts assume a German Axis in many places (the team menu
// name, asserts), so game["axis"] stays "german" for all game logic. A map
// script patched by the panel sets game["panel_axis"] to the nation the
// Axis side should look and sound like, and the panel's patched stock
// scripts ask axisLook() / axisPistol() / axisVoice() for asset names.
// This function swaps the rest: models, icons and scoreboard.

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
// _hud_teamscore have initialised (so it canSprint override them) and in the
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
	}
}

// ---------------------------------------------------------------- players

onPlayerConnect()
{
	for(;;)
	{
		level waittill("connecting", player);
		player resetCounters();
		player.panelfx_line1 = player newCallout(44, 1.2);
		player.panelfx_line2 = player newCallout(60, 0.9);
		player thread onSpawned();
	}
}

// Stock spawnPlayer() sets the objective line, then (after
// waittillframeend) notifies spawned_player, so our text replaces it.
onSpawned()
{
	self endon("disconnect");
	for(;;)
	{
		self waittill("spawned_player");
		// CoD2 defaults to 22 kHz sound, which dulls footsteps. The client
		// applies a new snd_khz on its next start and keeps it in its config.
		if(getCvarInt("panel_snd44") == 1 && !isDefined(self.pfx_sndset))
		{
			self.pfx_sndset = true;
			self setClientCvar("snd_khz", "44");
		}
		self.pfx_hitby = [];
		self.pfx_hittime = [];
		self setSpeed(0);
		self removeSprintBar();
		self thread sprintLoop();
		self updateStatsText();
		if(level.pfx_fun != "")
			self thread funSpawn();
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

// ---------------------------------------------------------------- sprint
// CoD2 has no sprint. With panel_sprint on, holding the hold-breath key
// (players bind SHIFT to +holdbreath once; scoped breath holding still
// works because sprint needs the sights down) while running forward and
// standing raises this player's speed through zk_libcod's per-player
// setSpeed (0 = back to g_speed). The client predicts with the speed in
// its player state, so movement stays smooth.
// Feel (close to real soldiers and to later CoD games):
//   - panel_sprint_pct (default 50): a fit soldier with gear sprints about
//     1.5x the CoD2 run (190 units/s ~ 4.8 m/s -> ~7 m/s)
//   - the speed builds up over 0.25 s instead of jumping
//   - firing ends the sprint; the key has to be pressed again (reloading,
//     even one started by pressing fire on an empty clip, does not)
//   - panel_sprint_time (default 5 s) of stamina; it refills only once the
//     key has been let go for half a second, about twice as slowly
//   - only starting a sprint needs solid ground; a CTF flag carrier cannot
//     sprint (the flag is heavy)
// A small bar at the bottom centre shows the stamina left.
sprintTicks()
{
	t = getCvarFloat("panel_sprint_time");
	if(t < 1)
		t = 5;
	if(t > 15)
		t = 15;
	return int(t * 20);
}

sprintPct()
{
	p = getCvarInt("panel_sprint_pct");
	if(p <= 0)
		p = 50;
	if(p > 150)
		p = 150;
	return p;
}

sprintLoop()
{
	self endon("disconnect");
	self endon("killed_player");
	self endon("spawned");

	full = sprintTicks();   // ticks of 0.05 s
	stamina = full;
	sprinting = false;
	exhausted = false;
	needRepress = false;    // a shot ended the sprint: let go of the key first
	released = 100;         // ticks since the key was let go
	ramp = 0;
	for(;;)
	{
		wait 0.05;
		if(getCvarInt("panel_sprint") != 1)
		{
			if(sprinting)
			{
				self setSpeed(0);
				sprinting = false;
			}
			stamina = full;
			exhausted = false;
			needRepress = false;
			self removeSprintBar();
			continue;
		}
		f = sprintTicks();
		if(f != full)
		{
			full = f;
			if(stamina > full)
				stamina = full;
		}

		held = self holdBreathButtonPressed();
		if(isDefined(self.pfx_fakehold))    // tests only: bots cannot press it
			held = self.pfx_fakehold;
		if(held)
			released = 0;
		else
		{
			released++;
			needRepress = false;
		}

		// Only a real shot ends a sprint. Pressing fire on an empty clip
		// starts a reload, and holding it during the reload fires nothing:
		// a soldier can run while reloading.
		firing = self isFiring();
		if(!firing && self attackButtonPressed() && !self isReloading() && self getCurrentWeaponClipAmmo() > 0)
			firing = true;
		if(isDefined(self.pfx_fakefire))    // tests only
			firing = self.pfx_fakefire;
		if(sprinting && firing)
			needRepress = true;

		canSprint = held && !exhausted && !needRepress && !firing && stamina > 0;
		if(canSprint)
			canSprint = !isDefined(self.flag) && self forwardButtonPressed() && !self aimButtonPressed() && self getStance() == "stand" && !self isMantling() && !self isUsingTurret();
		if(canSprint && !sprinting && !self isOnGround())
			canSprint = false;

		if(canSprint)
		{
			if(!sprinting)
			{
				sprinting = true;
				ramp = 0;
			}
			if(ramp < 5)
			{
				ramp++;
				base = getCvarInt("g_speed");
				if(base <= 0)
					base = 190;
				target = int(base * (100 + sprintPct()) / 100);
				self setSpeed(base + int((target - base) * ramp / 5));
			}
			stamina = stamina - 1;
			if(stamina <= 0)
			{
				exhausted = true;
				self setSpeed(0);
				sprinting = false;
			}
		}
		else if(sprinting)
		{
			self setSpeed(0);
			sprinting = false;
		}

		if(!sprinting && released >= 10 && stamina < full)
		{
			stamina = stamina + 0.5;
			if(stamina > full)
				stamina = full;
		}
		if(exhausted && !held && stamina >= full / 4)
			exhausted = false;

		self.pfx_stamina = stamina;
		self updateSprintBar(stamina, full);
	}
}

updateSprintBar(stamina, full)
{
	if(stamina >= full)
	{
		self removeSprintBar();
		return;
	}
	if(!isDefined(self.pfx_sprintbar))
	{
		bar = newClientHudElem(self);
		bar.horzAlign = "center";
		bar.vertAlign = "bottom";
		bar.alignX = "center";
		bar.alignY = "middle";
		bar.x = 0;
		bar.y = -24;
		bar.alpha = 0.75;
		bar.sort = 5;
		bar.archived = false;
		self.pfx_sprintbar = bar;
		self.pfx_barw = -1;
	}
	w = int(90 * stamina / full);
	if(w < 1)
		w = 1;
	if(w != self.pfx_barw)
	{
		self.pfx_barw = w;
		self.pfx_sprintbar setShader("white", w, 4);
	}
	if(stamina < full / 4)
		self.pfx_sprintbar.color = (1, 0.35, 0.3);
	else
		self.pfx_sprintbar.color = (1, 1, 1);
}

removeSprintBar()
{
	if(isDefined(self.pfx_sprintbar))
	{
		self.pfx_sprintbar destroy();
		self.pfx_sprintbar = undefined;
	}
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
		self.pers["pfx_assists"] = 0;
		self.pers["pfx_streak"] = 0;
		self.pers["pfx_captures"] = 0;
		self.pers["pfx_returns"] = 0;
		self.pers["pfx_gg"] = 0;
		self.pers["pfx_ggwins"] = 0;
		self.pers["pfx_funseen"] = 0;
	}
	return self.pers["pfx_" + name];
}

addStat(name, n)
{
	v = self stat(name);
	self.pers["pfx_" + name] = v + n;
}

setStat(name, v)
{
	self stat(name);
	self.pers["pfx_" + name] = v;
}

maxStat(name, v)
{
	if(v > self stat(name))
		self.pers["pfx_" + name] = v;
}

// Own match stats on the TAB scoreboard's objective line.
updateStatsText()
{
	if(!isPlayer(self) || getCvarInt("panel_fx_stats") != 1)
		return;
	if(isDefined(game["state"]) && game["state"] == "intermission")
		return;
	k = self stat("kills");
	d = self stat("deaths");
	hs = self stat("headshots");
	pct = 0;
	if(k > 0)
		pct = int(hs * 100 / k);
	sep = "  ^7|  ";
	t = goalText() + "\n";
	t = t + "^7Kills ^3" + k + sep + "Deaths ^3" + d + sep + "Assists ^3" + self stat("assists");
	t = t + sep + "K/D ^3" + ratioText(k, d) + sep + "Headshots ^3" + hs + " ^7(" + pct + "%)";
	t = t + sep + "Best streak ^3" + self stat("streak");
	if(getCvar("g_gametype") == "ctf")
		t = t + sep + "Flags ^3" + self stat("captures") + "^7 captured, ^3" + self stat("returns") + "^7 returned";
	if(level.pfx_fun == "gungame")
		t = t + sep + "Gun game level ^3" + (self stat("gg") + 1) + "/" + level.pfx_gg.size;
	self setClientCvar("cg_objectiveText", t);
}

ratioText(k, d)
{
	if(d <= 0)
		d = 1;
	h = int(k * 100 / d);
	whole = int(h / 100);
	frac = h - whole * 100;
	if(frac < 10)
		return whole + ".0" + frac;
	return whole + "." + frac;
}

goalText()
{
	gt = getCvar("g_gametype");
	lim = getCvarInt("scr_" + gt + "_scorelimit");
	name = gt;
	unit = "";
	switch(gt)
	{
	case "ctf":
		name = "Capture the Flag";
		unit = " captures";
		break;
	case "tdm":
		name = "Team Deathmatch";
		unit = " points";
		break;
	case "dm":
		name = "Deathmatch";
		unit = " points";
		break;
	case "sd":
		name = "Search and Destroy";
		unit = " rounds";
		break;
	case "hq":
		name = "Headquarters";
		unit = " points";
		break;
	}
	if(level.pfx_fun != "")
		name = name + " - " + funName();
	if(lim > 0)
		return "^3" + name + "^7  -  first to " + lim + unit;
	return "^3" + name;
}

funName()
{
	switch(level.pfx_fun)
	{
	case "gungame":
		return "Gun Game";
	case "headshots":
		return "Headshots only";
	case "pistols":
		return "Pistols only";
	case "snipers":
		return "Snipers only";
	}
	return "";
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

// Called first thing in Callback_PlayerDamage (self = victim): true drops
// the damage. Only the headshots fun mode blocks anything.
blockDamage(eAttacker, sMeansOfDeath, sHitLoc)
{
	if(level.pfx_fun != "headshots")
		return false;
	if(!isPlayer(eAttacker) || eAttacker == self)
		return false;
	if(isHeadshot(sHitLoc, sMeansOfDeath))
		return false;
	return true;
}

// Replaces the stock updateDamageFeedback call. self = attacker.
// Runs after the damage was applied, so a killing blow already left the
// victim in the "dead" session state.
damageFeedback(victim, sHitLoc, sMeansOfDeath)
{
	if(!isPlayer(self) || !isDefined(self.hud_damagefeedback))
		return;

	// remember who hurt the victim, for assists
	if(isPlayer(victim) && victim != self && victim.sessionstate == "playing")
		victim recordHit(self);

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

recordHit(attacker)
{
	if(!isDefined(self.pfx_hitby))
	{
		self.pfx_hitby = [];
		self.pfx_hittime = [];
	}
	for(i = 0; i < self.pfx_hitby.size; i++)
	{
		if(isDefined(self.pfx_hitby[i]) && self.pfx_hitby[i] == attacker)
		{
			self.pfx_hittime[i] = getTime();
			return;
		}
	}
	n = self.pfx_hitby.size;
	self.pfx_hitby[n] = attacker;
	self.pfx_hittime[n] = getTime();
}

// ---------------------------------------------------------------- kills

// Called right after the stock obituary. sMeansOfDeath is already
// MOD_HEAD_SHOT for head kills at that point, and in CTF a carrier still
// holds .flag (dropFlag comes later).
onPlayerKilled(victim, attacker, sMeansOfDeath)
{
	if(!isPlayer(victim))
		return;

	ended = 0;
	if(isDefined(victim.panelfx_streak))
		ended = victim.panelfx_streak;
	carrier = isDefined(victim.flag);
	hitby = victim.pfx_hitby;
	hittime = victim.pfx_hittime;
	victim.pfx_hitby = [];
	victim.pfx_hittime = [];
	victim resetCounters();
	victim removeSprintBar();
	victim addStat("deaths", 1);

	if(!isPlayer(attacker) || attacker == victim)
	{
		victim updateStatsText();
		return;
	}
	teamBased = (getCvar("g_gametype") != "dm");
	if(teamBased && isDefined(attacker.pers["team"]) && isDefined(victim.pers["team"]) && attacker.pers["team"] == victim.pers["team"])
	{
		victim updateStatsText();
		return;
	}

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

	leveled = false;
	if(level.pfx_fun == "gungame")
		leveled = attacker ggKill(victim, sMeansOfDeath);

	// assists: anyone else on the killer's side who hurt the victim in
	// the last 10 seconds
	announce = (getCvarInt("panel_fx_announce") == 1);
	if(isDefined(hitby))
	{
		for(i = 0; i < hitby.size; i++)
		{
			p = hitby[i];
			if(!isDefined(p) || !isPlayer(p) || p == attacker || p == victim)
				continue;
			if(now - hittime[i] > 10000)
				continue;
			if(teamBased && isDefined(p.pers["team"]) && isDefined(victim.pers["team"]) && p.pers["team"] == victim.pers["team"])
				continue;
			p addStat("assists", 1);
			p updateStatsText();
			if(announce)
				p thread showCallout(level.pfx["assist"], (0.85, 0.85, 0.85), undefined);
		}
	}

	attacker updateStatsText();
	victim updateStatsText();

	if(!announce)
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
	if(carrier)
		iprintln(attacker.name + "^7 killed the flag carrier " + victim.name);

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
	texts = [];
	colors = [];
	if(multi == 2)
	{
		texts[texts.size] = level.pfx["double"];
		colors[colors.size] = (1, 0.8, 0.3);
	}
	else if(multi == 3)
	{
		texts[texts.size] = level.pfx["triple"];
		colors[colors.size] = (1, 0.8, 0.3);
	}
	else if(multi >= 4)
	{
		texts[texts.size] = level.pfx["multi"];
		colors[colors.size] = (1, 0.8, 0.3);
	}
	if(carrier)
	{
		texts[texts.size] = level.pfx["carrier"];
		colors[colors.size] = (0.45, 0.85, 1);
	}
	if(headshot)
	{
		texts[texts.size] = level.pfx["headshot"];
		colors[colors.size] = (1, 0.38, 0.32);
	}
	if(leveled)
	{
		texts[texts.size] = level.pfx["levelup"];
		colors[colors.size] = (0.5, 1, 0.5);
	}
	if(isDefined(streakText))
	{
		texts[texts.size] = streakText;
		colors[colors.size] = (0.55, 0.8, 1);
	}
	if(firstblood)
	{
		texts[texts.size] = level.pfx["firstblood"];
		colors[colors.size] = (1, 0.38, 0.32);
	}
	if(texts.size > 0)
		attacker thread showCallout(texts[0], colors[0], texts[1]);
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

// ---------------------------------------------------------------- CTF

// Hooked into the stock ctf.gsc flag() loop: "take", "capture", "return".
onFlag(event, player)
{
	if(!isPlayer(player))
		return;
	t = undefined;
	c = (1, 1, 1);
	switch(event)
	{
	case "capture":
		player addStat("captures", 1);
		t = level.pfx["captured"];
		c = (1, 0.8, 0.3);
		break;
	case "return":
		player addStat("returns", 1);
		t = level.pfx["returned"];
		c = (0.45, 0.85, 1);
		break;
	case "take":
		t = level.pfx["taken"];
		break;
	}
	player updateStatsText();
	if(isDefined(t) && getCvarInt("panel_fx_announce") == 1)
		player thread showCallout(t, c, undefined);
}

// ---------------------------------------------------------------- fun modes

// Runs from each spawn until death (self = player).
funSpawn()
{
	self endon("disconnect");
	self endon("killed_player");
	self endon("spawned");

	if(self stat("funseen") == 0)
	{
		self setStat("funseen", 1);
		self thread showCallout(level.pfx["fun_" + level.pfx_fun], (1, 0.8, 0.3), undefined);
	}
	if(level.pfx_fun == "headshots")
		return;

	self takeGrenades();
	for(;;)
	{
		self enforceLoadout();
		wait 0.25;
	}
}

enforceLoadout()
{
	look = game["allies"];
	if(isDefined(self.pers["team"]) && self.pers["team"] == "axis")
		look = axisLook();
	switch(level.pfx_fun)
	{
	case "gungame":
		lvl = self stat("gg");
		if(lvl >= level.pfx_gg.size)
			lvl = level.pfx_gg.size - 1;
		self setLoadout(level.pfx_gg[lvl], "none");
		break;
	case "pistols":
		self setLoadout("none", pistolOf(look));
		break;
	case "snipers":
		self setLoadout(sniperOf(look), pistolOf(look));
		break;
	}
	self finishSwitch();
}

// A switchToWeapon right after the weapon was handed over (often mid-fire,
// on the killing shot) is dropped by the game and the player is left empty-
// handed until they press 1. Keep asking until the new gun is in hand, for
// a few seconds at most so a player can still pick their pistol later.
finishSwitch()
{
	if(!isDefined(self.pfx_want))
		return;
	if(self getCurrentWeapon() == self.pfx_want || self.pfx_wanttries <= 0)
	{
		self.pfx_want = undefined;
		return;
	}
	self.pfx_wanttries--;
	self switchToWeapon(self.pfx_want);
}

setLoadout(primary, secondary)
{
	changed = false;
	cur = self getWeaponSlotWeapon("primary");
	if(cur != primary)
	{
		if(cur != "none")
			self takeWeapon(cur);
		if(primary != "none")
		{
			self setWeaponSlotWeapon("primary", primary);
			self giveMaxAmmo(primary);
		}
		changed = true;
	}
	cur = self getWeaponSlotWeapon("primaryb");
	if(cur != secondary)
	{
		if(cur != "none")
			self takeWeapon(cur);
		if(secondary != "none")
		{
			self setWeaponSlotWeapon("primaryb", secondary);
			self giveMaxAmmo(secondary);
		}
		changed = true;
	}
	if(changed)
	{
		want = primary;
		if(want == "none")
			want = secondary;
		if(want != "none")
		{
			self switchToWeapon(want);
			self.pfx_want = want;
			self.pfx_wanttries = 20;    // 5 s at the 0.25 s loadout tick
		}
	}
}

takeGrenades()
{
	n = [];
	n[n.size] = "american";
	n[n.size] = "british";
	n[n.size] = "russian";
	n[n.size] = "german";
	for(i = 0; i < n.size; i++)
	{
		self takeWeapon("frag_grenade_" + n[i] + "_mp");
		self takeWeapon("smoke_grenade_" + n[i] + "_mp");
	}
}

pistolOf(look)
{
	switch(look)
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

sniperOf(look)
{
	switch(look)
	{
	case "american":
		return "springfield_mp";
	case "british":
		return "enfield_scope_mp";
	case "russian":
		return "mosin_nagant_sniper_mp";
	}
	return "kar98k_sniper_mp";
}

// self = killer. Returns true when the killer moved up a level.
ggKill(victim, sMeansOfDeath)
{
	// a melee kill also sets the victim back one level
	if(sMeansOfDeath == "MOD_MELEE" && isPlayer(victim))
	{
		v = victim stat("gg");
		if(v > 0)
			victim setStat("gg", v - 1);
	}
	lvl = self stat("gg");
	if(lvl >= level.pfx_gg.size - 1)
	{
		self addStat("ggwins", 1);
		iprintln(self.name + "^7 won ^3Gun Game^7! Everyone starts again from level 1.");
		players = getentarray("player", "classname");
		for(i = 0; i < players.size; i++)
		{
			players[i] setStat("gg", 0);
			players[i] updateStatsText();
		}
		return false;
	}
	self setStat("gg", lvl + 1);
	return true;
}

// ---------------------------------------------------------------- awards

// Hooked at the start of the stock endMap(). Stock endMap sets the
// winner line in this same frame; once it has, the line is replaced with
// winner + awards for everyone. The end-of-match scoreboard shows it.
onMatchEnd()
{
	if(getCvarInt("panel_fx_awards") != 1)
		return;
	waittillframeend;

	players = getentarray("player", "classname");
	line1 = awardRow(players, "score", "MVP", "") + awardRow(players, "kills", "Most kills", "  ^7|  ") + awardRow(players, "headshots", "Headshots", "  ^7|  ");
	third = awardRow(players, "assists", "Assists", "  ^7|  ");
	if(getCvar("g_gametype") == "ctf")
		third = awardRow(players, "captures", "Flags captured", "  ^7|  ");
	else if(level.pfx_fun == "gungame")
		third = awardRow(players, "ggwins", "Gun game wins", "  ^7|  ");
	line2 = awardRow(players, "streak", "Best streak", "") + third + awardRow(players, "deaths", "Most deaths", "  ^7|  ");
	t = winnerText(players) + "\n" + line1 + "\n" + line2;

	for(i = 0; i < players.size; i++)
		players[i] setClientCvar("cg_objectiveText", t);
	logPrint("PFX;awards;" + t + "\n");
}

winnerText(players)
{
	if(getCvar("g_gametype") == "dm")
	{
		best = bestOf(players, "score");
		if(isDefined(best))
			return best["player"].name + "^7 wins!";
		return "^3Draw";
	}
	a = getTeamScore("allies");
	x = getTeamScore("axis");
	an = nationTitle(game["allies"]);
	xn = nationTitle(axisLook());
	if(a > x)
		return "^3" + an + " win ^7" + a + " - " + x;
	if(x > a)
		return "^3" + xn + " win ^7" + x + " - " + a;
	return "^3Draw ^7" + a + " - " + x;
}

nationTitle(n)
{
	switch(n)
	{
	case "american":
		return "Americans";
	case "british":
		return "British";
	case "russian":
		return "Russians";
	}
	return "Germans";
}

awardRow(players, key, title, sep)
{
	row = bestOf(players, key);
	if(!isDefined(row))
		return "";
	return sep + "^7" + title + ": " + row["player"].name + " ^3" + row["value"];
}

bestOf(players, key)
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
	return row;
}
