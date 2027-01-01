// Đo trạng thái trong game cho tab Theo dõi của L4D2 Launcher.
// Cứ 3 giây ghi một file theo định dạng Prometheus; metrics.sh chép file đó cho node_exporter.
// Plugin chỉ đọc, không đổi gì trong game.
#pragma semicolon 1
#pragma newdecls required

#include <sourcemod>
#include <sdktools>

#define EVERY 3.0

public Plugin myinfo =
{
	name = "Launcher Metrics",
	author = "L4D2 Launcher",
	description = "Ghi so lieu trong game cho tab Theo doi",
	version = "1.0.0",
	url = ""
};

static const char CLASSES[][] = {"", "smoker", "boomer", "hunter", "spitter", "jockey", "charger", "witch", "tank"};

char g_path[PLATFORM_MAX_PATH], g_temp[PLATFORM_MAX_PATH];
ConVar g_mode, g_difficulty, g_decay;
float g_since, g_last, g_gap;
int g_ticks;

public void OnPluginStart()
{
	BuildPath(Path_SM, g_path, sizeof(g_path), "data/launcher_metrics.prom");
	BuildPath(Path_SM, g_temp, sizeof(g_temp), "data/launcher_metrics.tmp");
	g_mode = FindConVar("mp_gamemode");
	g_difficulty = FindConVar("z_difficulty");
	g_decay = FindConVar("pain_pills_decay_rate");
	Restart();
	Write(0.0); // game trống thì ngủ, không có khung hình nào; ghi trước để app biết plugin đã chạy
}

public void OnMapStart() { Restart(); }

// Lúc nạp map game đứng yên vài giây, không tính là giật.
void Restart()
{
	g_since = g_last = GetEngineTime();
	g_gap = 0.0;
	g_ticks = 0;
}

public void OnGameFrame()
{
	float now = GetEngineTime();
	if (now - g_last > g_gap) g_gap = now - g_last;
	g_last = now;
	g_ticks++;
	if (now - g_since < EVERY) return;
	Write(float(g_ticks) / (now - g_since));
	Restart();
}

// Nhãn Prometheus: thoát \ và ", bỏ ký tự điều khiển.
void Label(const char[] text, char[] out, int size)
{
	int n = 0;
	for (int i = 0; text[i] != '\0' && n < size - 2; i++)
	{
		int c = text[i] & 0xFF;
		if (c < 0x20 || c == 0x7F) continue;
		if (c == '"' || c == '\\') out[n++] = '\\';
		out[n++] = text[i];
	}
	out[n] = '\0';
}

void Write(float tickrate)
{
	File f = OpenFile(g_temp, "w");
	if (f == null) return;

	char map[128], mode[64], difficulty[64];
	GetCurrentMap(map, sizeof(map));
	Label(map, map, sizeof(map));
	if (g_mode != null) g_mode.GetString(mode, sizeof(mode));
	if (g_difficulty != null) g_difficulty.GetString(difficulty, sizeof(difficulty));
	Label(mode, mode, sizeof(mode));
	Label(difficulty, difficulty, sizeof(difficulty));
	f.WriteLine("l4d2_game_info{map=\"%s\",mode=\"%s\",difficulty=\"%s\"} 1", map, mode, difficulty);
	f.WriteLine("l4d2_tickrate %.1f", tickrate);
	f.WriteLine("l4d2_tickrate_target %.1f", 1.0 / GetTickInterval());
	f.WriteLine("l4d2_frame_gap_max_ms %.1f", g_gap * 1000.0);
	f.WriteLine("l4d2_map_seconds %.0f", map[0] ? GetGameTime() : 0.0);
	f.WriteLine("l4d2_entities %d", GetEntityCount());
	f.WriteLine("l4d2_entities_max %d", GetMaxEntities());
	f.WriteLine("l4d2_players_max %d", MaxClients);

	int common = 0, witch = 0;
	if (map[0])
	{
		for (int e = -1; (e = FindEntityByClassname(e, "infected")) != -1;)
			if (GetEntProp(e, Prop_Data, "m_iHealth") > 0) common++;
		for (int e = -1; (e = FindEntityByClassname(e, "witch")) != -1;) witch++;
	}
	f.WriteLine("l4d2_infected{class=\"common\"} %d", common);

	int humans = 0, joining = 0, count[9];
	count[7] = witch;
	for (int i = 1; i <= MaxClients; i++)
	{
		if (!IsClientConnected(i)) continue;
		if (!IsFakeClient(i))
		{
			humans++;
			if (!IsClientInGame(i)) joining++;
		}
		if (IsClientInGame(i)) Player(f, i, count);
	}
	f.WriteLine("l4d2_players %d", humans);
	f.WriteLine("l4d2_players_joining %d", joining);
	for (int c = 1; c < sizeof(CLASSES); c++) f.WriteLine("l4d2_infected{class=\"%s\"} %d", CLASSES[c], count[c]);

	delete f;
	RenameFile(g_path, g_temp);
}

void Player(File f, int i, int count[9])
{
	int team = GetClientTeam(i);
	bool bot = IsFakeClient(i), alive = IsPlayerAlive(i);
	char state[16], class[16], raw[MAX_NAME_LENGTH], name[MAX_NAME_LENGTH * 2 + 2];
	int health = alive ? GetClientHealth(i) : 0;
	state = alive ? "alive" : "dead";

	if (team == 3)
	{
		int c = GetEntProp(i, Prop_Send, "m_zombieClass");
		if (c < 1 || c > 8) c = 0;
		bool ghost = GetEntProp(i, Prop_Send, "m_isGhost") != 0;
		if (ghost) state = "ghost";
		else if (c == 8 && alive && GetEntProp(i, Prop_Send, "m_isIncapacitated")) // tank đang ngã chết
		{
			state = "dead";
			health = 0;
			alive = false;
		}
		if (alive && !ghost) count[c]++;
		strcopy(class, sizeof(class), CLASSES[c]);
		if (bot && (c != 8 || !alive)) return; // quái máy chỉ cần đếm, riêng Tank thì xem máu
	}
	else if (team == 2 && alive)
	{
		if (GetEntProp(i, Prop_Send, "m_isHangingFromLedge")) state = "hanging";
		else if (GetEntProp(i, Prop_Send, "m_isIncapacitated")) state = "down";
		else
		{
			float decay = g_decay != null ? g_decay.FloatValue : 0.27;
			float extra = GetEntPropFloat(i, Prop_Send, "m_healthBuffer")
				- (GetGameTime() - GetEntPropFloat(i, Prop_Send, "m_healthBufferTime")) * decay;
			if (extra > 0.0) health += RoundToFloor(extra);
			if (GetEntProp(i, Prop_Send, "m_currentReviveCount") >= 2) state = "last";
		}
	}
	else if (team != 2 && bot) return;

	GetClientName(i, raw, sizeof(raw));
	Label(raw, name, sizeof(name));
	char who[200];
	FormatEx(who, sizeof(who), "id=\"%d\",name=\"%s\"", GetClientUserId(i), name);
	f.WriteLine("l4d2_player_info{%s,team=\"%d\",bot=\"%d\",class=\"%s\",state=\"%s\"} 1", who, team, bot, class, state);
	f.WriteLine("l4d2_player_health{%s} %d", who, health);
	if (bot) return;
	f.WriteLine("l4d2_player_ping_ms{%s} %.0f", who, GetClientAvgLatency(i, NetFlow_Outgoing) * 1000.0);
	f.WriteLine("l4d2_player_loss_percent{%s} %.1f", who, GetClientAvgLoss(i, NetFlow_Both) * 100.0);
	f.WriteLine("l4d2_player_connected_seconds{%s} %.0f", who, GetClientTime(i));
}
