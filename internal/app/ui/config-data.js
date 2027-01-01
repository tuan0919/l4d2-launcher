// Các ô của tab Cấu hình. k: tên cvar, t: kiểu ô (không ghi = bật/tắt), l: nhãn, d: mô tả, o: lựa chọn [giá trị, nhãn, tên khác…].
// Thêm cvar mới: thêm ô ở đây, ghi file .cfg chứa nó vào ../cvar-files.json, thêm bản Anh vào en-config.js.
const CONFIG = {
 "slots": [
  {"k":"l4d_multislots_max_survivors","t":"number","l":"Max Survivors","d":"Số lượng Survivors tối đa cho phép trên server."},
  {"k":"l4d_multislots_min_survivors","t":"number","l":"Min Survivors","d":"Số lượng Survivors tối thiểu lúc nào cũng có mặt."},
  {"k":"l4d_multislots_bot_items_delete","l":"Xóa đồ của bot","d":"Xóa vật phẩm của bot sinh tồn khi bị kick do dư bot."},
  {"k":"l4d_multislots_spawn_survivors_roundstart","l":"Spawn round start","d":"Tự động tạo đủ lượng bot khi bắt đầu round."},
  {"k":"l4d_multislots_alive_bot_time","t":"number","l":"Alive Bot Time (s)","d":"Cấp bot sống hay chết. Người vào sau sẽ chết nếu rời Start quá X giây (0: Luôn cấp bot sống)."},
  {"k":"l4d_multislots_spec_message_interval","t":"number","l":"Thông báo Spec","d":"Khoảng thời gian nhắc nhở Spec tham gia team (0: Tắt)."},
  {"k":"l4d_multislots_respawnhp","t":"number","l":"Respawn HP","d":"Số máu thực tế (HP cơ bản) khi 5+ player spawn."},
  {"k":"l4d_multislots_respawnbuffhp","t":"number","l":"Respawn Buff HP","d":"Số máu tạm thời (Buffer HP) khi 5+ player spawn."},
  {"k":"l4d_multislots_firstweapon","t":"select","l":"Slot 1: First Weapon","d":"Vũ khí chính khi spawn bot.","o":[["0","None"],["1","Auto-Shotgun"],["2","SPAS"],["3","M16"],["4","SCAR"],["5","AK47"],["6","SG552"],["7","Mil Sniper"],["8","AWP"],["9","Scout"],["10","Hunt Rif"],["11","M60"],["12","Grenade Launcher"],["13","SMG"],["14","Sil SMG"],["15","MP5"],["16","Pump Shot"],["17","Chrome Shot"],["18","Random T1"],["19","Random T2"],["20","Random T3"]]},
  {"k":"l4d_multislots_secondweapon","t":"select","l":"Slot 2: Second Weapon","d":"Vũ khí phụ cho bot/người mới.","o":[["0","Only Pistol"],["1","Dual Pistol"],["2","Magnum"],["3","Chainsaw"],["4","Melee from map"],["5","Random"]]},
  {"k":"l4d_multislots_thirdweapon","t":"select","l":"Slot 3: Ném","d":"Bom/Mìn.","o":[["0","None"],["1","Molotov"],["2","Pipe Bomb"],["3","Bile Jar"],["4","Random"]]},
  {"k":"l4d_multislots_forthweapon","t":"select","l":"Slot 4: Cứu Thương","d":"Túi/Sốc điện.","o":[["0","None"],["1","Medkit"],["2","Defib"],["3","Incendiary Pack"],["4","Explosive Pack"],["5","Random"]]},
  {"k":"l4d_multislots_fifthweapon","t":"select","l":"Slot 5: Thuốc","d":"Thuốc.","o":[["0","None"],["1","Pills"],["2","Adrenaline"],["3","Random"]]},
  {"k":"l4d_multislots_saferoom_extra_first_aid","l":"Extra Medkits (Saferoom)","d":"Sinh thêm túi cứu thương ở saferoom tương ứng với số người."},
  {"k":"l4d_multislots_finale_extra_first_aid","l":"Extra Medkits (Finale)","d":"Sinh thêm túi cứu thương ở vòng chung kết."},
  {"k":"l4d_multislots_no_second_free_spawn","t":"radio","l":"Second Free Spawn","d":"Khi chuyển team lần 2 hoặc out ra vào lại cùng 1 ván.","o":[["0","Lấy hồi sinh Free"],["1","Chết (Ngoài Safe)"],["2","Luôn Chết"]]},
  {"k":"l4d_multislots_dead_bot_method","t":"radio","l":"Cách Sinh Bot Chết","d":"Cách người vào trễ hoặc bot nhận án tử.","o":[["0","Spawn & Tự sát"],["1","Spawn trong tủ cứu"]]},
  {"k":"l4d_multislots_free_spawn_crash_player","l":"Vào Lại Do Crash","d":"Người chơi crash xong join lại sẽ không bị tước súng."},
  {"k":"l4d_multislots_respawn_invincibletime","t":"number","l":"Thời Gian Bất Tử (s)","d":"Thời gian bất tử sau khi spawn ngoài Safe Zone (0: Tắt)."},
  {"k":"l4d_multislots_join_command_block","l":"Chặn lệnh Join (!js)","d":"Không cho người dùng tự ấn lệnh join."},
  {"k":"l4d_multislots_versus_command_balance","l":"Auto Balance (Versus)","d":"Bật kiểm tra team balance ở Versus."},
  {"k":"l4d_multislots_versus_teams_unbalance_limit","t":"number","l":"Unbalance Limit","d":"Chênh lệch 2 bên để kích hoạt ép cân bằng."}
 ],
 "bots": [
  {"k":"l4d_infectedbots_allow","l":"Enable Plugin","d":"Kích hoạt plugin InfectedBots."},
  {"k":"l4d_infectedbots_sm_zss_disable_gamemode","t":"multi-checkbox","l":"Disable !zss (Suicide)","d":"Cấm phe Zombie dùng lệnh !zss tự sát.","o":[["1","Coop/Realism"],["2","Versus/Scavenge"],["4","Survival"]]}
 ],
 "botData": [
  {"k":"coop_versus_enable","l":"Playable SI","d":"Cho phép người chơi tham gia phe Zombie trong mode đang chọn (!ji)."},
  {"k":"coop_versus_human_limit","t":"number","l":"Max Human SI","d":"Số lượng người chơi tối đa phe Infected trong coop_versus."},
  {"k":"max_specials","t":"number","l":"Max Specials","d":"Tổng số SI xuất hiện cùng lúc."},
  {"k":"smoker_limit","t":"number","l":"Smoker Limit","d":"Tối đa Smoker."},
  {"k":"boomer_limit","t":"number","l":"Boomer Limit","d":"Tối đa Boomer."},
  {"k":"hunter_limit","t":"number","l":"Hunter Limit","d":"Tối đa Hunter."},
  {"k":"spitter_limit","t":"number","l":"Spitter Limit","d":"Tối đa Spitter."},
  {"k":"jockey_limit","t":"number","l":"Jockey Limit","d":"Tối đa Jockey."},
  {"k":"charger_limit","t":"number","l":"Charger Limit","d":"Tối đa Charger."},
  {"k":"tank_limit","t":"number","l":"Tank Limit","d":"Số Tank tối đa."},
  {"k":"tank_spawn_probability","t":"number","l":"Tank Spawn Probability (%)","d":"Tỷ lệ spawn Tank theo block hiện tại."},
  {"k":"tank_health","t":"number","l":"Tank Health","d":"Máu cơ bản của Tank."},
  {"k":"tank_spawn_final","l":"Tank Spawn Finale","d":"Cho phép Tank spawn ở map finale."},
  {"k":"witch_max_limit","t":"number","l":"Witch Limit","d":"Số Witch tối đa."},
  {"k":"witch_spawn_time_min","t":"number","l":"Min Witch Spawn Time","d":"Thời gian chờ nhỏ nhất để spawn Witch (giây)."},
  {"k":"witch_spawn_time_max","t":"number","l":"Max Witch Spawn Time","d":"Thời gian chờ lớn nhất để spawn Witch (giây)."},
  {"k":"life","t":"number","l":"SI Life Time","d":"Thời gian SI tồn tại trước khi tự despawn."},
  {"k":"spawn_time_min","t":"number","l":"Min Spawn Time","d":"Thời gian chờ nhỏ nhất (giây)."},
  {"k":"spawn_time_max","t":"number","l":"Max Spawn Time","d":"Thời gian chờ lớn nhất (giây)."}
 ],
 "weapons": [
  ["ak47","AK-47"],
  ["autoshotgun","Auto Shotgun"],
  ["awp","AWP Sniper"],
  ["chromeshotgun","Chrome Shotgun"],
  ["grenadelauncher","Grenade Launcher"],
  ["huntingrifle","Hunting Rifle"],
  ["m60","M60"],
  ["magnum","Magnum / Desert Eagle"],
  ["militarysniper","Military Sniper"],
  ["mp5","MP5"],
  ["pistol","Pistol"],
  ["pumpshotgun","Pump Shotgun"],
  ["rifle","M16 Rifle"],
  ["rifledesert","Desert Rifle (SCAR)"],
  ["scout","Scout Sniper"],
  ["sg552","SG552"],
  ["smg","SMG (Uzi)"],
  ["smgsilenced","Silenced SMG (Mac-10)"],
  ["spasshotgun","SPAS Shotgun"]
 ],
 "targets": [
  ["SI_multi","Special Infected"],
  ["common_multi","Common Infected"],
  ["tank_multi","Tank"],
  ["witch_multi","Witch"]
 ],
 "notify": [
  {"k":"l4d2_redannounce_enable","l":"Chat notification","d":"Bật/tắt thông báo Death/Incap qua plugin Tuan_l4d2_death_incap_red."},
  {"k":"l4d2_redannounce_announce_elite_si_kill","l":"Elite SI Tag (chat)","d":"Hiện tag Elite trong thông báo survivor kill SI của chat đỏ."},
  {"k":"tuan_notify_core_screen_hud_notification","l":"Screen hud notification","d":"Hiển thị thông báo lên HUD trên màn hình."},
  {"k":"tuan_notify_core_kill_feed","l":"Kill feed HUD","d":"Hiển thị kill feed bên phải khi bật Screen HUD."},
  {"k":"tuan_notify_member_evt_enable","l":"Bật Events member","d":"Bật/tắt module thông báo sự kiện phụ."},
  {"k":"tuan_notify_member_evt_notify_healed_other","l":"Heal Other","d":"Thông báo khi cứu thương người B&W."},
  {"k":"tuan_notify_member_evt_notify_go_bnw","l":"Go B&W","d":"Thông báo khi một người rơi vào B&W."},
  {"k":"tuan_notify_member_evt_notify_revived_other","l":"Revive Other","d":"Thông báo khi gọi người khác dậy."},
  {"k":"tuan_notify_member_evt_notify_self_revived","l":"Self Revive","d":"Thông báo khi tự đứng dậy."},
  {"k":"tuan_notify_member_evt_notify_remote_item_save","l":"Remote Item Save","d":"Thông báo khi dùng pills/adrenaline cứu đồng đội từ xa."},
  {"k":"tuan_notify_member_evt_notify_throw_molotov","l":"Throw Molotov","d":"Thông báo khi ném Molotov."},
  {"k":"tuan_notify_member_evt_notify_throw_pipebomb","l":"Throw Pipebomb","d":"Thông báo khi ném Pipebomb."},
  {"k":"tuan_notify_member_evt_notify_throw_vomitjar","l":"Throw Vomitjar","d":"Thông báo khi ném Bile."},
  {"k":"tuan_notify_member_evt_notify_explode_gascan","l":"Explode Gascan","d":"Thông báo nổ bình xăng."},
  {"k":"tuan_notify_member_evt_notify_explode_fuel_barrel","l":"Explode Fuel Barrel","d":"Thông báo nổ thùng dầu."},
  {"k":"tuan_notify_member_evt_notify_explode_propanecanister","l":"Explode Propane","d":"Thông báo nổ bình gas."},
  {"k":"tuan_notify_member_evt_notify_explode_oxygentank","l":"Explode Oxygen","d":"Thông báo nổ bình oxy."},
  {"k":"tuan_notify_member_evt_notify_explode_barricade_gascan","l":"Explode Barricade","d":"Thông báo nổ barricade gascan."},
  {"k":"tuan_notify_member_evt_notify_explode_gas_pump","l":"Explode Gas Pump","d":"Thông báo nổ trụ xăng."},
  {"k":"tuan_notify_member_evt_notify_explode_fireworks_crate","l":"Explode Fireworks","d":"Thông báo nổ thùng pháo hoa."},
  {"k":"tuan_notify_member_evt_notify_explode_oil_drum","l":"Explode Oil Drum","d":"Thông báo nổ thùng dầu custom."},
  {"k":"tuan_notify_member_evt_notify_gear_give","l":"Gear Give","d":"Thông báo khi đưa đồ đồng đội."},
  {"k":"tuan_notify_member_evt_notify_gear_grab","l":"Gear Grab","d":"Thông báo khi lấy đồ từ đồng đội."},
  {"k":"tuan_notify_member_evt_notify_gear_swap","l":"Gear Swap","d":"Thông báo khi đổi đồ với đồng đội."}
 ],
 "incapped": [
  [
   {"k":"Tuan_l4d_incapped_weapons_allow","l":"Enable Plugin","d":"0=Off, 1=On."},
   {"k":"Tuan_l4d_incapped_weapons_modes","t":"csv-checkbox","l":"Modes On","d":"Chọn mode bật plugin. Bỏ trống = tất cả mode.","o":[["coop","Coop"],["realism","Realism"],["versus","Versus"],["scavenge","Scavenge"],["survival","Survival"]]},
   {"k":"Tuan_l4d_incapped_weapons_modes_off","t":"csv-checkbox","l":"Modes Off","d":"Chọn mode tắt plugin. Bỏ trống = không mode nào bị tắt.","o":[["coop","Coop"],["realism","Realism"],["versus","Versus"],["scavenge","Scavenge"],["survival","Survival"]]},
   {"k":"Tuan_l4d_incapped_weapons_modes_tog","t":"number","l":"Modes Toggle Mask","d":"Bitmask mode: 0=All, 1=Coop, 2=Survival, 4=Versus, 8=Scavenge."}
  ],
  [
   {"k":"Tuan_l4d_incapped_weapons_delay_adren","t":"number","l":"Adren Revive Delay (s)","d":"Thời gian chờ self-revive sau khi dùng adrenaline (0=Off)."},
   {"k":"Tuan_l4d_incapped_weapons_delay_pills","t":"number","l":"Pills Revive Delay (s)","d":"Thời gian chờ self-revive sau khi dùng pills (0=Off)."},
   {"k":"Tuan_l4d_incapped_weapons_delay_text","t":"radio","l":"Delay Text","d":"Hiển thị countdown khi revive delay.","o":[["0","Off"],["1","Chat"],["2","Hint"]]},
   {"k":"Tuan_l4d_incapped_weapons_friendly","t":"number","l":"Friendly Fire Scale","d":"Hệ số damage lên survivor khác khi đang incapped."},
   {"k":"Tuan_l4d_incapped_weapons_heal_adren","t":"number","l":"Adren Heal Amount","d":"-1=Revive, 0=Off, số dương = hồi máu khi incapped."},
   {"k":"Tuan_l4d_incapped_weapons_heal_pills","t":"number","l":"Pills Heal Amount","d":"-1=Revive, 0=Off, số dương = hồi máu khi incapped."},
   {"k":"Tuan_l4d_incapped_weapons_heal_revive","t":"radio","l":"Revive Into B&W","d":"Áp trạng thái đen trắng khi revive bằng item.","o":[["0","Off"],["1","Pills"],["2","Adren"],["3","Both"]]},
   {"k":"Tuan_l4d_incapped_weapons_heal_text","t":"radio","l":"Heal Hint Text","d":"Gợi ý có thể dùng pills/adrenaline khi đang incapped.","o":[["0","Off"],["1","Chat"],["2","Hint"]]},
   {"k":"Tuan_l4d_incapped_weapons_health","t":"number","l":"Revive Main Health","d":"Máu thật sau self-revive."}
  ],
  [
   {"k":"Tuan_l4d_incapped_weapons_melee","l":"Melee Friendly Fire","d":"L4D2: Cho phép melee từ survivor incapped gây damage lên survivor khác."},
   {"k":"Tuan_l4d_incapped_weapons_pistol","l":"Give Pistol On Incap","d":"L4D2: 0=không cấp pistol, 1=cấp pistol mặc định game."},
   {"k":"Tuan_l4d_incapped_weapons_restrict","t":"csv-checkbox","l":"Restricted Weapon IDs","d":"Tick để chặn weapon khi đang incapped.","o":[["2","SMG (Uzi)","smg"],["3","Pump Shotgun","pumpshotgun"],["4","Auto Shotgun","autoshotgun"],["5","M16 Rifle","rifle"],["6","Hunting Rifle","huntingrifle"],["7","Silenced SMG (Mac-10)","smgsilenced"],["8","Chrome Shotgun","chromeshotgun"],["9","Desert Rifle (SCAR)","rifledesert"],["10","Military Sniper","militarysniper"],["11","SPAS Shotgun","spasshotgun"],["12","First Aid Kit","medkit"],["13","Molotov"],["14","Pipe Bomb"],["15","Pain Pills"],["19","Melee"],["20","Chainsaw"],["21","Grenade Launcher","grenadelauncher"],["23","Adrenaline"],["24","Defibrillator","defib"],["25","Vomitjar"],["26","AK-47","ak47"],["30","Incendiary Ammo Pack","upgradepack_incendiary"],["31","Explosive Ammo Pack","upgradepack_explosive"],["33","MP5","mp5"],["34","SG552","sg552"],["35","AWP Sniper","awp"],["36","Scout Sniper","scout"],["37","M60","m60"]]},
   {"k":"Tuan_l4d_incapped_weapons_revive","t":"radio","l":"Revive Animation Mode","d":"Cơ chế animation khi self-revive.","o":[["0","Off"],["1","Interruptible"],["2","Restart On Damage"],["3","No Interrupt"],["4","Godmode"]]},
   {"k":"Tuan_l4d_incapped_weapons_throw","l":"Allow Throw Animation","d":"0=Chặn đứng dậy khi ném lựu đạn, 1=Cho phép animation ném."}
  ]
 ],
 "elite": [
  {"k":"l4d2_elite_si_core_enable","l":"Bật hệ Elite Core","d":"Bật/tắt hệ gán Elite SI và subtype."},
  {"k":"l4d2_elite_reward_enable","l":"Bật hệ Reward","d":"Bật/tắt toàn bộ hệ thưởng Temp HP."},
  {"k":"l4d2_elite_reward_si_enable","l":"Bật thưởng SI","d":"Bật/tắt thưởng khi hạ SI (elite và normal nếu có bật normal reward)."},
  {"k":"l4d2_elite_reward_normal_si_enable","l":"Bật thưởng Normal SI","d":"Cho phép SI thường (không elite) cũng nhận reward Temp HP khi bị hạ."},
  {"k":"l4d2_elite_reward_witch_enable","l":"Bật thưởng Witch","d":"Bật/tắt thưởng khi hạ Witch."},
  {"k":"l4d2_elite_reward_temp_hp_limit","t":"number","l":"Giới hạn HP tối đa","d":"Ngưỡng HP thật + HP tạm sau khi cộng thưởng."},
  {"k":"l4d2_elite_reward_normal_si_amount","t":"number","l":"Normal SI Reward","d":"HP thưởng khi hạ SI thường (không elite). Chỉ dùng khi bật Normal SI Reward."},
  {"k":"l4d2_elite_reward_headshot_bonus_enable","l":"Headshot Bonus","d":"Nhân thưởng nếu kết liễu bằng headshot."},
  {"k":"l4d2_elite_reward_headshot_bonus_multiplier","t":"number","l":"Headshot Multiplier","d":"Hệ số nhân thưởng khi headshot (ví dụ 2.0)."},
  {"k":"l4d2_elite_reward_scale_by_difficulty","l":"Scale theo độ khó","d":"Bật nhân thưởng theo z_difficulty hiện tại."},
  {"k":"l4d2_elite_reward_diff_easy","t":"number","l":"Easy Multiplier","d":"Hệ số thưởng khi độ khó easy."},
  {"k":"l4d2_elite_reward_diff_normal","t":"number","l":"Normal Multiplier","d":"Hệ số thưởng khi độ khó normal."},
  {"k":"l4d2_elite_reward_diff_hard","t":"number","l":"Hard/Advanced Multiplier","d":"Hệ số thưởng khi độ khó hard/advanced."},
  {"k":"l4d2_elite_reward_diff_expert","t":"number","l":"Expert Multiplier","d":"Hệ số thưởng khi độ khó impossible/expert."},
  {"k":"l4d2_elite_reward_witch_mode","t":"radio","l":"Witch Reward Mode","d":"Cách phát thưởng khi hạ Witch.","o":[["0","Chỉ attacker"],["1","Toàn team sống"]]},
  {"k":"l4d2_elite_reward_witch_amount","t":"number","l":"Witch Reward Amount","d":"Lượng thưởng cơ bản khi hạ Witch."},
  {"k":"l4d2_elite_reward_show_hint","l":"Hiện Hint Reward","d":"Bật/tắt instructor hint khi nhận thưởng."},
  {"k":"l4d2_elite_reward_hint_color_normal_si","t":"text","l":"Hint Color Normal SI","d":"Màu hint khi hạ normal SI, định dạng: R G B (mặc định 255 255 255)."},
  {"k":"l4d2_elite_reward_hint_color_elite_si","t":"text","l":"Hint Color Elite SI","d":"Màu hint khi hạ elite SI, định dạng: R G B (mặc định 255 255 0)."},
  {"k":"l4d2_elite_si_core_spawn_chance","t":"number","l":"Elite Spawn Chance (%)","d":"Tỷ lệ SI spawn ra trở thành Elite trước khi roll subtype."},
  {"k":"l4d2_elite_si_core_spawn_cooldown","t":"number","l":"Elite Spawn Cooldown (s)","d":"Khoảng nghỉ tối thiểu giữa 2 lần spawn Elite thành công. Mặc định 20 giây."},
  {"k":"l4d2_elite_si_core_hp_multiplier","t":"number","l":"Elite HP Multiplier","d":"Hệ số buff máu cho Elite SI."},
  {"k":"l4d2_elite_si_core_tank_hp_multiplier","t":"number","l":"Elite Tank HP Multiplier","d":"Hệ số buff máu riêng cho Elite Tank, không dùng chung với Elite SI thường."},
  {"k":"l4d2_elite_si_hardsi_director_enable","l":"HardSI Director Enable","d":"Bật/tắt module director cho Abnormal Behavior (chỉ chạy nhịp nb_assault, không exec cfg dùng chung)."},
  {"k":"l4d2_elite_si_hardsi_director_assault_interval","t":"number","l":"HardSI Director Assault Interval","d":"Tần suất chạy nb_assault (giây). 0 = tắt."},
  {"k":"l4d2_elite_si_core_spawn_announce","l":"Chat Spawn Announce","d":"Bật/tắt thông báo Elite spawn trong chat (không đẩy HUD script)."},
  {"k":"l4d2_redannounce_announce_elite_si_kill","l":"Elite Type In Kill Message","d":"Hiện tên loại elite cụ thể trong kill/incap message thay vì chỉ \"Elite SI\"."},
  {"k":"l4d2_elite_si_core_smoker_force_subtype","t":"number","l":"Force Smoker Subtype (test)","d":"0=random, 1 ép Abnormal Behavior, 2 ép Strange Movement, 28 ép Pull Weapon Drop, 29 ép Toxic Gas, 30 ép Ignitor để test."},
  {"k":"l4d2_elite_si_core_boomer_force_subtype","t":"number","l":"Force Boomer Subtype (test)","d":"0=random, 1 hoặc 27 để ép Abnormal Behavior hoặc Flashbang."}
 ],
 "eliteTypes": {
  "smoker": {
   "reward": {"k":"l4d2_elite_reward_smoker","t":"number","l":"Smoker Reward","d":"HP thưởng khi hạ Elite Smoker."},
   "sections": [
    [
     "Smoker - Abnormal Behavior",
     [
      {"k":"l4d2_elite_si_core_smoker_abnormal_subtype_chance","t":"number","l":"Smoker Abnormal Weight","d":"Trọng số roll subtype Abnormal Behavior của Smoker."},
      {"k":"l4d2_elite_si_hardsi_smoker_enable","l":"Smoker HardSI Enable","d":"Bật/tắt Abnormal Behavior cho Smoker elite."}
     ]
    ],
    [
     "Smoker - Strange Movement",
     [
      {"k":"l4d2_elite_si_core_smoker_movement_subtype_chance","t":"number","l":"Smoker Strange Movement Weight","d":"Trọng số roll subtype Strange Movement của Smoker sau khi đã spawn thành Elite."},
      {"k":"l4d2_elite_si_infected_movement_smoker_enable","l":"Smoker Movement Enable","d":"Bật/tắt Strange Movement cho Smoker elite bot."},
      {"k":"l4d2_elite_si_infected_movement_smoker_mode","t":"radio","l":"Smoker Movement Mode","d":"Giữ movement cho Smoker sau khi bắn lưỡi.","o":[["0","Only shoot"],["1","While pull"],["2","Pull + hanging"]]},
      {"k":"l4d2_elite_si_infected_movement_smoker_delay","t":"number","l":"Smoker Movement Delay","d":"Độ trễ trước khi mở movement cho Smoker."},
      {"k":"l4d2_elite_si_infected_movement_smoker_speed","t":"number","l":"Smoker Movement Speed","d":"Tốc độ Smoker trong cửa sổ Strange Movement."}
     ]
    ],
    [
     "Smoker - Pull Weapon Drop",
     [
      {"k":"l4d2_elite_si_core_smoker_pull_weapon_drop_subtype_chance","t":"number","l":"Smoker Pull Weapon Drop Weight","d":"Trọng số roll subtype Pull Weapon Drop của Smoker sau khi đã spawn thành Elite."},
      {"k":"l4d2_elite_si_smoker_pull_weapon_drop_enable","l":"Smoker Pull Weapon Drop Enable","d":"Bật/tắt chủng Pull Weapon Drop cho Smoker elite bot. Khi kéo trúng survivor, survivor sẽ làm rớt vũ khí đang cầm."}
     ]
    ],
    [
     "Smoker - Toxic Gas",
     [
      {"k":"l4d2_elite_si_core_smoker_toxic_gas_subtype_chance","t":"number","l":"Smoker Toxic Gas Weight","d":"Trọng số roll subtype Toxic Gas của Smoker sau khi đã spawn thành Elite."},
      {"k":"l4d2_elite_si_smoker_toxic_gas_enable","l":"Smoker Toxic Gas Enable","d":"Bật/tắt chủng Toxic Gas cho Smoker elite bot."},
      {"k":"l4d2_elite_si_smoker_toxic_gas_speed_multiplier","t":"number","l":"Smoker Toxic Gas Speed Multiplier","d":"Hệ số tốc độ di chuyển của Smoker Toxic Gas."},
      {"k":"l4d2_elite_si_smoker_toxic_gas_cloud_cooldown","t":"number","l":"Smoker Toxic Gas Cloud Cooldown","d":"Cooldown xả khói khi Toxic Gas Smoker bị shove. Khói lúc chết không chịu cooldown này."},
      {"k":"l4d2_elite_si_smoker_toxic_gas_cloud_duration","t":"number","l":"Smoker Toxic Gas Cloud Duration","d":"Thời lượng tồn tại của làn khói độc."},
      {"k":"l4d2_elite_si_smoker_toxic_gas_cloud_radius","t":"number","l":"Smoker Toxic Gas Cloud Radius","d":"Bán kính gây sát thương của làn khói độc."},
      {"k":"l4d2_elite_si_smoker_toxic_gas_damage_per_second","t":"number","l":"Smoker Toxic Gas Damage Per Second","d":"Sát thương mỗi giây của làn khói độc lên survivor đứng trong vùng."},
      {"k":"l4d2_elite_si_smoker_toxic_gas_damage_interval","t":"number","l":"Smoker Toxic Gas Damage Interval","d":"Khoảng thời gian giữa các lần tick damage của làn khói độc."},
      {"k":"l4d2_elite_si_smoker_toxic_gas_hint_enable","l":"Smoker Toxic Gas Hint Enable","d":"Hiện instructor hint cho survivor đang nhận damage từ làn khói độc."},
      {"k":"l4d2_elite_si_smoker_toxic_gas_hint_color","t":"text","l":"Smoker Toxic Gas Hint Color","d":"Màu instructor hint của làn khói độc, định dạng: R G B."},
      {"k":"l4d2_elite_si_smoker_toxic_gas_hint_interval","t":"number","l":"Smoker Toxic Gas Hint Interval","d":"Khoảng nghỉ tối thiểu giữa các instructor hint cho cùng một survivor."}
     ]
    ],
    [
     "Smoker - Ignitor",
     [
      {"k":"l4d2_elite_si_core_smoker_ignitor_subtype_chance","t":"number","l":"Smoker Ignitor Weight","d":"Trọng số roll subtype Ignitor của Smoker sau khi đã spawn thành Elite."},
      {"k":"l4d2_elite_si_smoker_ignitor_enable","l":"Smoker Ignitor Enable","d":"Bật/tắt chủng Ignitor cho Smoker elite bot."},
      {"k":"l4d2_elite_si_smoker_ignitor_burn_duration","t":"number","l":"Smoker Ignitor Burn Duration","d":"Thời gian survivor bị đốt sau khi dính tongue grab hoặc melee từ Ignitor Smoker."},
      {"k":"l4d2_elite_si_smoker_ignitor_burn_damage_per_second","t":"number","l":"Smoker Ignitor Burn Damage Per Second","d":"Sát thương mỗi giây của debuff cháy do Ignitor Smoker gây ra."},
      {"k":"l4d2_elite_si_smoker_ignitor_burn_interval","t":"number","l":"Smoker Ignitor Burn Interval","d":"Khoảng thời gian giữa các lần tick damage của debuff cháy và bãi lửa."},
      {"k":"l4d2_elite_si_smoker_ignitor_death_fire_duration","t":"number","l":"Smoker Ignitor Death Fire Duration","d":"Thời gian tồn tại của bãi lửa được tạo dưới chân Ignitor Smoker khi chết."},
      {"k":"l4d2_elite_si_smoker_ignitor_death_fire_radius","t":"number","l":"Smoker Ignitor Death Fire Radius","d":"Bán kính gây sát thương của bãi lửa khi Ignitor Smoker chết."},
      {"k":"l4d2_elite_si_smoker_ignitor_death_fire_damage_per_second","t":"number","l":"Smoker Ignitor Death Fire Damage Per Second","d":"Sát thương mỗi giây của bãi lửa khi Ignitor Smoker chết."},
      {"k":"l4d2_elite_si_smoker_ignitor_hint_enable","l":"Smoker Ignitor Hint Enable","d":"Hiện instructor hint tiếng Anh cho survivor đang nhận damage cháy từ Ignitor Smoker."},
      {"k":"l4d2_elite_si_smoker_ignitor_hint_color","t":"text","l":"Smoker Ignitor Hint Color","d":"Màu instructor hint của Ignitor Smoker, định dạng: R G B."},
      {"k":"l4d2_elite_si_smoker_ignitor_hint_interval","t":"number","l":"Smoker Ignitor Hint Interval","d":"Khoảng nghỉ tối thiểu giữa các instructor hint của Ignitor Smoker cho cùng một survivor."}
     ]
    ]
   ]
  },
  "boomer": {
   "reward": {"k":"l4d2_elite_reward_boomer","t":"number","l":"Boomer Reward","d":"HP thưởng khi hạ Elite Boomer."},
   "sections": [
    [
     "Boomer - Abnormal Behavior",
     [
      {"k":"l4d2_elite_si_core_boomer_abnormal_subtype_chance","t":"number","l":"Boomer Abnormal Weight","d":"Trọng số roll subtype Abnormal Behavior của Boomer."},
      {"k":"l4d2_elite_si_hardsi_boomer_enable","l":"Boomer HardSI Enable","d":"Bật/tắt Abnormal Behavior cho Boomer elite."},
      {"k":"l4d2_elite_si_hardsi_boomer_bhop","l":"Boomer HardSI Bhop","d":"Bật/tắt bhop pressure cho Boomer HardSI."}
     ]
    ],
    [
     "Boomer - Flashbang",
     [
      {"k":"l4d2_elite_si_core_boomer_flashbang_subtype_chance","t":"number","l":"Boomer Flashbang Weight","d":"Trọng số roll subtype Flashbang của Boomer."},
      {"k":"l4d2_elite_si_boomer_flashbang_enable","l":"Boomer Flashbang Enable","d":"Bật/tắt chủng Flashbang cho Boomer elite bot."},
      {"k":"l4d2_elite_si_boomer_flashbang_sight_angle","t":"number","l":"Boomer Flashbang Sight Angle","d":"Góc nhìn để survivor bị ảnh hưởng bởi flash."},
      {"k":"l4d2_elite_si_boomer_flashbang_close_range","t":"number","l":"Boomer Flashbang Close Range","d":"Ngưỡng khoảng cách cho cường độ flash mạnh nhất."},
      {"k":"l4d2_elite_si_boomer_flashbang_medium_range","t":"number","l":"Boomer Flashbang Medium Range","d":"Ngưỡng khoảng cách cho flash trung bình."},
      {"k":"l4d2_elite_si_boomer_flashbang_far_range","t":"number","l":"Boomer Flashbang Far Range","d":"Ngưỡng khoảng cách cho flash xa."},
      {"k":"l4d2_elite_si_boomer_flashbang_close_duration","t":"number","l":"Boomer Flashbang Close Duration","d":"Thời lượng fade khi đứng gần vụ nổ."},
      {"k":"l4d2_elite_si_boomer_flashbang_medium_duration","t":"number","l":"Boomer Flashbang Medium Duration","d":"Thời lượng fade ở tầm trung."},
      {"k":"l4d2_elite_si_boomer_flashbang_far_duration","t":"number","l":"Boomer Flashbang Far Duration","d":"Thời lượng fade ở tầm xa."},
      {"k":"l4d2_elite_si_boomer_flashbang_distant_duration","t":"number","l":"Boomer Flashbang Distant Duration","d":"Thời lượng fade khi còn nhìn thấy nhưng đứng ngoài ngưỡng xa."},
      {"k":"l4d2_elite_si_boomer_flashbang_blocked_duration","t":"number","l":"Boomer Flashbang Blocked Duration","d":"Thời lượng fade tối thiểu khi flash bị che hoặc ngoài góc nhìn."},
      {"k":"l4d2_elite_si_boomer_flashbang_color","t":"text","l":"Boomer Flashbang Color","d":"Màu fade, định dạng: R G B."},
      {"k":"l4d2_elite_si_boomer_flashbang_alpha","t":"number","l":"Boomer Flashbang Alpha","d":"Độ đậm fade (0-255)."}
     ]
    ],
    [
     "Boomer - Leaker",
     [
      {"k":"l4d2_elite_si_core_boomer_leaker_subtype_chance","t":"number","l":"Boomer Leaker Weight","d":"Trọng số roll subtype Leaker của Boomer."},
      {"k":"l4d2_elite_si_boomer_leaker_enable","l":"Boomer Leaker Enable","d":"Bật/tắt chủng Leaker cho Boomer elite bot."},
      {"k":"l4d2_elite_si_boomer_leaker_approach_range","t":"number","l":"Boomer Leaker Approach Range","d":"Khoảng cách tối đa để Leaker Boomer áp sát survivor trước khi chuẩn bị nổ."},
      {"k":"l4d2_elite_si_boomer_leaker_prepare_range","t":"number","l":"Boomer Leaker Prepare Range","d":"Khoảng cách tới survivor để Leaker Boomer ngồi xuống và bắt đầu đếm ngược tự nổ."},
      {"k":"l4d2_elite_si_boomer_leaker_prepare_duration","t":"number","l":"Boomer Leaker Prepare Duration","d":"Thời gian Leaker Boomer ngồi chờ trước khi tự phát nổ."},
      {"k":"l4d2_elite_si_boomer_leaker_speed_multiplier","t":"number","l":"Boomer Leaker Speed Multiplier","d":"Hệ số tốc độ của Leaker Boomer khi áp sát survivor."},
      {"k":"l4d2_elite_si_boomer_leaker_fire_patch_duration","t":"number","l":"Boomer Leaker Fire Patch Duration","d":"Thời gian tồn tại của bãi lửa do Leaker Boomer tạo ra khi nổ."},
      {"k":"l4d2_elite_si_boomer_leaker_fire_patch_radius","t":"number","l":"Boomer Leaker Fire Patch Radius","d":"Bán kính bãi lửa do Leaker Boomer tạo ra khi nổ."},
      {"k":"l4d2_elite_si_boomer_leaker_fire_patch_damage_per_second","t":"number","l":"Boomer Leaker Fire Patch Damage Per Second","d":"Sát thương mỗi giây của bãi lửa Leaker Boomer lên cả survivor lẫn infected."},
      {"k":"l4d2_elite_si_boomer_leaker_fire_damage_interval","t":"number","l":"Boomer Leaker Fire Damage Interval","d":"Khoảng thời gian giữa các lần tick damage của bãi lửa Leaker Boomer."}
     ]
    ]
   ]
  },
  "hunter": {
   "reward": {"k":"l4d2_elite_reward_hunter","t":"number","l":"Hunter Reward","d":"HP thưởng khi hạ Elite Hunter."},
   "sections": [
    [
     "Hunter - Abnormal Behavior",
     [
      {"k":"l4d2_elite_si_core_hunter_abnormal_subtype_chance","t":"number","l":"Hunter Abnormal Weight","d":"Trọng số roll subtype Abnormal Behavior của Hunter."},
      {"k":"l4d2_elite_si_hardsi_hunter_enable","l":"Hunter HardSI Enable","d":"Bật/tắt Abnormal Behavior cho Hunter elite."},
      {"k":"l4d2_elite_si_hardsi_hunter_fast_pounce_distance","t":"number","l":"Hunter HardSI Fast Pounce Distance","d":"Khoảng cách kích hoạt fast pounce."},
      {"k":"l4d2_elite_si_hardsi_hunter_pounce_vertical_limit","t":"number","l":"Hunter HardSI Pounce Vertical Limit","d":"Giới hạn góc đứng khi pounce."},
      {"k":"l4d2_elite_si_hardsi_hunter_aim_offset_sensitivity","t":"number","l":"Hunter HardSI Aim Offset","d":"Độ nhạy lệch góc aim để ép đổi hướng pounce."},
      {"k":"l4d2_elite_si_hardsi_hunter_straight_pounce_distance","t":"number","l":"Hunter HardSI Straight Pounce Distance","d":"Khoảng cách giữ pounce thẳng."},
      {"k":"l4d2_elite_si_hardsi_hunter_leap_away_block_enable","l":"Hunter HardSI LeapAway Block","d":"Chặn leap-away assault behavior theo logic AI_HardSI."}
     ]
    ],
    [
     "Hunter - Target Switch",
     [
      {"k":"l4d2_elite_si_core_hunter_target_switch_subtype_chance","t":"number","l":"Hunter Target Switch Weight","d":"Trọng số roll subtype Target Switch của Hunter."},
      {"k":"l4d2_elite_si_hunter_target_switch_enable","l":"Hunter Target Switch Enable","d":"Bật/tắt chủng Target Switch cho Hunter elite bot."},
      {"k":"l4d2_elite_si_hunter_target_switch_check_interval","t":"number","l":"Hunter Target Switch Check Interval","d":"Chu kỳ kiểm tra nạn nhân đã incap để đổi mục tiêu."},
      {"k":"l4d2_elite_si_hunter_target_switch_release_delay","t":"number","l":"Hunter Target Switch Release Delay","d":"Độ trễ ngắn trước khi hunter tái bật pounce sang mục tiêu mới."},
      {"k":"l4d2_elite_si_hunter_target_switch_retarget_range","t":"number","l":"Hunter Target Switch Retarget Range","d":"Tầm tìm survivor còn đứng để hunter chuyển mục tiêu."},
      {"k":"l4d2_elite_si_hunter_target_switch_leap_speed","t":"number","l":"Hunter Target Switch Leap Speed","d":"Tốc độ phóng khi hunter chuyển sang mục tiêu mới."}
     ]
    ],
    [
     "Hunter - Heroic",
     [
      {"k":"l4d2_elite_si_core_hunter_heroic_subtype_chance","t":"number","l":"Hunter Heroic Weight","d":"Trọng số roll subtype Heroic của Hunter."},
      {"k":"l4d2_elite_si_hunter_heroic_enable","l":"Hunter Heroic Enable","d":"Bật/tắt chủng Heroic cho Hunter elite bot."},
      {"k":"l4d2_elite_si_hunter_heroic_explode_time","t":"number","l":"Hunter Heroic Explode Time","d":"Thời gian đếm ngược của pipebomb tính từ lúc Hunter thả xuống hoặc chết."},
      {"k":"l4d2_elite_si_hunter_heroic_damage","t":"number","l":"Hunter Heroic Damage","d":"Sát thương khổng lồ gây ra khi pipebomb phát nổ."},
      {"k":"l4d2_elite_si_hunter_heroic_radius","t":"number","l":"Hunter Heroic Radius","d":"Bán kính gây sát thương của vụ nổ pipebomb."}
     ]
    ]
   ]
  },
  "spitter": {
   "reward": {"k":"l4d2_elite_reward_spitter","t":"number","l":"Spitter Reward","d":"HP thưởng khi hạ Elite Spitter."},
   "sections": [
    [
     "Spitter - Abnormal Behavior",
     [
      {"k":"l4d2_elite_si_core_spitter_abnormal_subtype_chance","t":"number","l":"Spitter Abnormal Weight","d":"Trọng số roll subtype Abnormal Behavior của Spitter."},
      {"k":"l4d2_elite_si_hardsi_spitter_enable","l":"Spitter HardSI Enable","d":"Bật/tắt Abnormal Behavior cho Spitter elite."},
      {"k":"l4d2_elite_si_hardsi_spitter_bhop","l":"Spitter HardSI Bhop","d":"Bật/tắt bhop pressure cho Spitter HardSI."}
     ]
    ],
    [
     "Spitter - Strange Movement",
     [
      {"k":"l4d2_elite_si_core_spitter_ability_subtype_chance","t":"number","l":"Spitter Strange Movement Weight","d":"Trọng số roll subtype Strange Movement của Spitter."},
      {"k":"l4d2_elite_si_infected_movement_spitter_enable","l":"Spitter Movement Enable","d":"Bật/tắt Strange Movement cho Spitter elite bot."},
      {"k":"l4d2_elite_si_infected_movement_spitter_delay","t":"number","l":"Spitter Movement Delay","d":"Độ trễ trước khi mở movement cho Spitter."},
      {"k":"l4d2_elite_si_infected_movement_spitter_speed","t":"number","l":"Spitter Movement Speed","d":"Tốc độ Spitter trong cửa sổ Strange Movement."}
     ]
    ],
    [
     "Spitter - Acid Pool",
     [
      {"k":"l4d2_elite_si_core_spitter_acid_pool_subtype_chance","t":"number","l":"Spitter Acid Pool Weight","d":"Trọng số roll subtype Acid Pool của Spitter."},
      {"k":"l4d2_elite_si_spitter_acid_pool_enable","l":"Spitter Acid Pool Enable","d":"Bật/tắt chủng Acid Pool cho Spitter elite bot."},
      {"k":"l4d2_elite_si_spitter_acid_pool_speed_multiplier","t":"number","l":"Spitter Acid Pool Speed Multiplier","d":"Hệ số tốc độ di chuyển của Spitter Acid Pool."},
      {"k":"l4d2_elite_si_spitter_acid_pool_trail_cooldown","t":"number","l":"Spitter Acid Pool Trail Cooldown","d":"Cooldown giữa các bãi acid tự động tạo khi Acid Pool Spitter di chuyển."},
      {"k":"l4d2_elite_si_spitter_acid_pool_jump_cooldown","t":"number","l":"Spitter Acid Pool Jump Cooldown","d":"Cooldown giữa các lần nhảy để tạo bãi acid của Acid Pool Spitter."},
      {"k":"l4d2_elite_si_spitter_acid_pool_melee_cooldown","t":"number","l":"Spitter Acid Pool Melee Cooldown","d":"Cooldown giữa các bãi acid tạo ra khi Acid Pool Spitter cào trúng survivor."},
      {"k":"l4d2_elite_si_spitter_acid_pool_approach_range","t":"number","l":"Spitter Acid Pool Approach Range","d":"Khoảng cách tối đa để Acid Pool Spitter chủ động áp sát survivor gần nhất."},
      {"k":"l4d2_elite_si_spitter_acid_pool_jump_range","t":"number","l":"Spitter Acid Pool Jump Range","d":"Khoảng cách mục tiêu mà Acid Pool Spitter sẽ ưu tiên nhảy vào để rải acid."},
      {"k":"l4d2_elite_si_spitter_acid_pool_trail_min_distance","t":"number","l":"Spitter Acid Pool Trail Min Distance","d":"Khoảng cách tối thiểu phải di chuyển trước khi tạo thêm một bãi acid trail mới."}
     ]
    ],
    [
     "Spitter - Sneaky",
     [
      {"k":"l4d2_elite_si_core_spitter_sneaky_subtype_chance","t":"number","l":"Spitter Sneaky Weight","d":"Trọng số roll subtype Sneaky của Spitter."},
      {"k":"l4d2_elite_si_spitter_sneaky_enable","l":"Spitter Sneaky Enable","d":"Bật/tắt chủng Sneaky cho Spitter elite bot."},
      {"k":"l4d2_elite_si_spitter_sneaky_retreat_range","t":"number","l":"Spitter Sneaky Retreat Range","d":"Khoảng cách survivor tiến gần để Sneaky Spitter ưu tiên lùi ra xa."},
      {"k":"l4d2_elite_si_spitter_sneaky_retreat_speed_multiplier","t":"number","l":"Spitter Sneaky Retreat Speed Multiplier","d":"Hệ số tốc độ khi Sneaky Spitter lùi khỏi survivor."},
      {"k":"l4d2_elite_si_spitter_sneaky_cloak_alpha","t":"number","l":"Spitter Sneaky Cloak Alpha","d":"Độ alpha khi Sneaky Spitter tàng hình. 102 tương đương mờ khoảng 60%."},
      {"k":"l4d2_elite_si_spitter_sneaky_cloak_duration","t":"number","l":"Spitter Sneaky Cloak Duration","d":"Thời gian Sneaky Spitter giữ trạng thái tàng hình trong mỗi chu kỳ."},
      {"k":"l4d2_elite_si_spitter_sneaky_cloak_cooldown","t":"number","l":"Spitter Sneaky Cloak Cooldown","d":"Khoảng nghỉ trước khi Sneaky Spitter có thể vào chu kỳ tàng hình tiếp theo sau burst acid."},
      {"k":"l4d2_elite_si_spitter_sneaky_shot_interval","t":"number","l":"Spitter Sneaky Shot Interval","d":"Khoảng thời gian giữa 2 phát acid liên tiếp của Sneaky Spitter."},
      {"k":"l4d2_elite_si_spitter_sneaky_shot_spread_distance","t":"number","l":"Spitter Sneaky Shot Spread Distance","d":"Độ lệch vị trí của phát acid thứ 2 để ưu tiên mở rộng bãi acid hoặc phủ sang mục tiêu khác."},
      {"k":"l4d2_elite_si_spitter_sneaky_shot_range","t":"number","l":"Spitter Sneaky Shot Range","d":"Khoảng cách tối đa để Sneaky Spitter chọn survivor cho burst acid."}
     ]
    ]
   ]
  },
  "jockey": {
   "reward": {"k":"l4d2_elite_reward_jockey","t":"number","l":"Jockey Reward","d":"HP thưởng khi hạ Elite Jockey."},
   "sections": [
    [
     "Jockey - Abnormal Behavior",
     [
      {"k":"l4d2_elite_si_core_jockey_abnormal_subtype_chance","t":"number","l":"Jockey Abnormal Weight","d":"Trọng số roll subtype Abnormal Behavior của Jockey."},
      {"k":"l4d2_elite_si_hardsi_jockey_enable","l":"Jockey HardSI Enable","d":"Bật/tắt Abnormal Behavior cho Jockey elite."},
      {"k":"l4d2_elite_si_hardsi_jockey_hop_distance","t":"number","l":"Jockey HardSI Hop Distance","d":"Khoảng cách kích hoạt hop pressure."}
     ]
    ],
    [
     "Jockey - Jumper",
     [
      {"k":"l4d2_elite_si_core_jockey_jumper_subtype_chance","t":"number","l":"Jockey Jumper Weight","d":"Trọng số roll subtype Jumper của Jockey."},
      {"k":"l4d2_elite_si_jockey_jumper_enable","l":"Jockey Jumper Enable","d":"Bật/tắt chủng Jumper cho Jockey elite bot."},
      {"k":"l4d2_elite_si_jockey_jumper_force","t":"number","l":"Jockey Jumper Force","d":"Lực đẩy thẳng đứng áp lên survivor khi Jockey Jumper đang ride."},
      {"k":"l4d2_elite_si_jockey_jumper_time_min","t":"number","l":"Jockey Jumper Min Delay","d":"Thời gian tối thiểu trước lần nhảy tiếp theo."},
      {"k":"l4d2_elite_si_jockey_jumper_time_max","t":"number","l":"Jockey Jumper Max Delay","d":"Thời gian tối đa trước lần nhảy tiếp theo."}
     ]
    ],
    [
     "Jockey - Heroic",
     [
      {"k":"l4d2_elite_si_core_jockey_heroic_subtype_chance","t":"number","l":"Jockey Heroic Weight","d":"Trọng số roll subtype Heroic của Jockey."},
      {"k":"l4d2_elite_si_jockey_heroic_enable","l":"Jockey Heroic Enable","d":"Bật/tắt chủng Heroic cho Jockey elite bot."},
      {"k":"l4d2_elite_si_jockey_heroic_explode_time","t":"number","l":"Jockey Heroic Explode Time","d":"Thời gian đếm ngược pipebomb từ lúc Jockey Heroic bắt survivor."},
      {"k":"l4d2_elite_si_jockey_heroic_damage","t":"number","l":"Jockey Heroic Damage","d":"Sát thương fallback của pipebomb Jockey Heroic nếu Survivor Damage bị tắt."},
      {"k":"l4d2_elite_si_jockey_heroic_radius","t":"number","l":"Jockey Heroic Radius","d":"Bán kính gây sát thương của pipebomb Jockey Heroic."},
      {"k":"l4d2_elite_si_jockey_heroic_survivor_damage","t":"number","l":"Jockey Heroic Survivor Damage","d":"Sát thương trực tiếp lên survivor trong bán kính khi pipebomb nổ."}
     ]
    ]
   ]
  },
  "charger": {
   "reward": {"k":"l4d2_elite_reward_charger","t":"number","l":"Charger Reward","d":"HP thưởng khi hạ Elite Charger."},
   "sections": [
    [
     "Charger - Abnormal Behavior",
     [
      {"k":"l4d2_elite_si_core_charger_abnormal_subtype_chance","t":"number","l":"Charger Abnormal Weight","d":"Trọng số roll subtype Abnormal Behavior của Charger."},
      {"k":"l4d2_elite_si_hardsi_charger_enable","l":"Charger HardSI Enable","d":"Bật/tắt Abnormal Behavior cho Charger elite."},
      {"k":"l4d2_elite_si_hardsi_charger_bhop","l":"Charger HardSI Bhop","d":"Bật/tắt bhop pressure cho Charger HardSI."},
      {"k":"l4d2_elite_si_hardsi_charger_charge_distance","t":"number","l":"Charger HardSI Charge Distance","d":"Khoảng cách ưu tiên chuẩn bị charge."},
      {"k":"l4d2_elite_si_hardsi_charger_health_threshold","t":"number","l":"Charger HardSI Health Threshold","d":"Ngưỡng HP ép charge."},
      {"k":"l4d2_elite_si_hardsi_charger_aim_offset_sensitivity","t":"number","l":"Charger HardSI Aim Offset","d":"Độ nhạy retarget khi mục tiêu đang nhìn charger."}
     ]
    ],
    [
     "Charger Elite Subtype Roll",
     [
      {"k":"l4d2_elite_si_core_charger_steering_subtype_chance","t":"number","l":"Charger Steering Weight","d":"Trọng số roll subtype ChargerSteering của Charger."},
      {"k":"l4d2_elite_si_core_charger_action_subtype_chance","t":"number","l":"Charger Action Weight","d":"Trọng số roll subtype ChargerAction của Charger."}
     ]
    ],
    [
     "Charger - Unstoppable",
     [
      {"k":"l4d2_elite_si_core_charger_unstoppable_subtype_chance","t":"number","l":"Charger Unstoppable Weight","d":"Trọng số roll subtype Unstoppable của Charger."},
      {"k":"l4d2_elite_si_charger_unstoppable_enable","l":"Charger Unstoppable Enable","d":"Bật/tắt chủng Unstoppable cho Charger elite bot."},
      {"k":"l4d2_elite_si_charger_unstoppable_carry_duration","t":"number","l":"Charger Unstoppable Carry Duration","d":"Thời gian thả giữa chừng khi carry."},
      {"k":"l4d2_elite_si_charger_unstoppable_charge_cooldown","t":"number","l":"Charger Unstoppable Charge Cooldown","d":"Cooldown ngắn tái tạo charge."},
      {"k":"l4d2_elite_si_charger_unstoppable_knockback_force","t":"number","l":"Charger Unstoppable Knockback Force","d":"Lực hất ngang."},
      {"k":"l4d2_elite_si_charger_unstoppable_knockback_up_force","t":"number","l":"Charger Unstoppable Knockback Up Force","d":"Lực tung lên trời."}
     ]
    ]
   ]
  },
  "tank": {
   "sections": [
    [
     "Tank Reward",
     [
      {"k":"l4d2_elite_reward_tank_enable","l":"Bật thưởng Tank","d":"Bật/tắt thưởng khi hạ Tank."},
      {"k":"l4d2_elite_reward_tank_mode","t":"radio","l":"Tank Reward Mode","d":"Cách phát thưởng khi hạ Tank.","o":[["0","Chỉ attacker"],["1","Toàn team sống"]]},
      {"k":"l4d2_elite_reward_tank_amount","t":"number","l":"Tank Reward Amount","d":"Lượng thưởng cơ bản khi hạ Tank."}
     ]
    ],
    [
     "Tank - Abnormal Behavior",
     [
      {"k":"l4d2_elite_si_core_tank_abnormal_subtype_chance","t":"number","l":"Tank Abnormal Weight","d":"Trọng số roll subtype Abnormal Behavior của Tank."},
      {"k":"l4d2_elite_si_hardsi_tank_enable","l":"Tank HardSI Enable","d":"Bật/tắt Abnormal Behavior cho Tank elite."},
      {"k":"l4d2_elite_si_hardsi_tank_bhop","l":"Tank HardSI Bhop","d":"Bật/tắt bhop pressure cho Tank HardSI."},
      {"k":"l4d2_elite_si_hardsi_tank_allow_rock","l":"Tank HardSI Allow Rock","d":"Cho phép/tắt ném đá của Tank HardSI."},
      {"k":"l4d2_elite_si_hardsi_tank_smart_rock_enable","l":"Tank HardSI Smart Rock","d":"Bật/tắt smart rock target adjustment."},
      {"k":"l4d2_elite_si_hardsi_tank_smart_rock_range","t":"number","l":"Tank HardSI Smart Rock Range","d":"Bán kính tìm mục tiêu cho smart rock."},
      {"k":"l4d2_elite_si_hardsi_tank_smart_rock_aim_offset","t":"number","l":"Tank HardSI Smart Rock Aim Offset","d":"Ngưỡng góc aim để quyết định retarget smart rock."}
     ]
    ],
    [
     "Tank - Strange Movement",
     [
      {"k":"l4d2_elite_si_core_tank_movement_subtype_chance","t":"number","l":"Tank Strange Movement Weight","d":"Trọng số roll subtype Strange Movement của Tank."},
      {"k":"l4d2_elite_si_infected_movement_tank_enable","l":"Tank Movement Enable","d":"Bật/tắt Strange Movement cho Tank elite bot."},
      {"k":"l4d2_elite_si_infected_movement_tank_delay","t":"number","l":"Tank Movement Delay","d":"Độ trễ trước khi mở movement cho Tank."},
      {"k":"l4d2_elite_si_infected_movement_tank_speed","t":"number","l":"Tank Movement Speed","d":"Tốc độ Tank trong cửa sổ Strange Movement."}
     ]
    ],
    [
     "Tank - Ignitor",
     [
      {"k":"l4d2_elite_si_core_tank_ignitor_subtype_chance","t":"number","l":"Tank Ignitor Weight","d":"Trọng số roll subtype Ignitor của Tank sau khi đã spawn thành Elite."},
      {"k":"l4d2_elite_si_tank_ignitor_enable","l":"Tank Ignitor Enable","d":"Bật/tắt chủng Ignitor cho Tank elite bot. Tank luôn bốc cháy, miễn nhiễm lửa, ném burning rock tạo bãi lửa khi va chạm."},
      {"k":"l4d2_elite_si_tank_ignitor_fire_duration","t":"number","l":"Tank Ignitor Fire Duration","d":"Thời gian tồn tại của bãi lửa (inferno) tạo ra khi burning rock va chạm."},
      {"k":"l4d2_elite_si_tank_ignitor_rock_damage_bonus","t":"number","l":"Tank Ignitor Rock Damage Bonus (%)","d":"Phần trăm damage bonus thêm khi burning rock trúng survivor."}
     ]
    ],
    [
     "Tank - Explosive",
     [
      {"k":"l4d2_elite_si_core_tank_explosive_subtype_chance","t":"number","l":"Tank Explosive Weight","d":"Trọng số roll subtype Explosive của Tank sau khi đã spawn thành Elite."},
      {"k":"l4d2_elite_si_tank_explosive_enable","l":"Tank Explosive Enable","d":"Bật/tắt chủng Explosive cho Tank elite bot. Rock ném ra sẽ nổ khi va chạm, gây AOE damage và rung màn hình."},
      {"k":"l4d2_elite_si_tank_explosive_damage","t":"number","l":"Tank Explosive AOE Damage","d":"Damage AOE của vụ nổ khi rock va chạm (scale theo khoảng cách)."},
      {"k":"l4d2_elite_si_tank_explosive_radius","t":"number","l":"Tank Explosive Radius","d":"Bán kính vụ nổ gây damage."},
      {"k":"l4d2_elite_si_tank_explosive_shake_amplitude","t":"number","l":"Tank Explosive Shake Amplitude","d":"Cường độ rung màn hình khi nổ."},
      {"k":"l4d2_elite_si_tank_explosive_shake_frequency","t":"number","l":"Tank Explosive Shake Frequency","d":"Tần số rung màn hình."},
      {"k":"l4d2_elite_si_tank_explosive_shake_duration","t":"number","l":"Tank Explosive Shake Duration","d":"Thời gian rung màn hình (giây)."},
      {"k":"l4d2_elite_si_tank_explosive_shake_radius","t":"number","l":"Tank Explosive Shake Radius","d":"Bán kính ảnh hưởng của hiệu ứng rung màn hình."},
      {"k":"l4d2_elite_si_tank_explosive_direct_hit_bonus","t":"number","l":"Tank Explosive Direct Hit Bonus","d":"Damage bonus thêm khi rock trúng trực tiếp survivor (nổ ngay dưới chân)."}
     ]
    ]
   ]
  }
 },
 "defaults": {
  "l4d2_redannounce_enable": "1",
  "l4d2_elite_si_core_spawn_cooldown": "20.0",
  "l4d2_elite_si_core_spawn_announce": "1",
  "l4d2_elite_si_core_spawn_chance": "50",
  "l4d2_elite_si_core_hp_multiplier": "2.5",
  "l4d2_elite_si_core_tank_hp_multiplier": "1.2",
  "l4d2_elite_si_core_smoker_abnormal_subtype_chance": "1",
  "l4d2_elite_si_core_smoker_movement_subtype_chance": "1",
  "l4d2_elite_si_core_smoker_pull_weapon_drop_subtype_chance": "1",
  "l4d2_elite_si_core_smoker_toxic_gas_subtype_chance": "1",
  "l4d2_elite_si_core_smoker_ignitor_subtype_chance": "1",
  "l4d2_elite_si_core_boomer_abnormal_subtype_chance": "1",
  "l4d2_elite_si_core_boomer_leaker_subtype_chance": "1",
  "l4d2_elite_si_core_hunter_target_switch_subtype_chance": "1",
  "l4d2_elite_si_core_hunter_heroic_subtype_chance": "1",
  "l4d2_elite_si_core_hunter_abnormal_subtype_chance": "1",
  "l4d2_elite_si_core_spitter_abnormal_subtype_chance": "1",
  "l4d2_elite_si_core_spitter_ability_subtype_chance": "1",
  "l4d2_elite_si_core_spitter_acid_pool_subtype_chance": "1",
  "l4d2_elite_si_core_spitter_sneaky_subtype_chance": "1",
  "l4d2_elite_si_core_jockey_abnormal_subtype_chance": "1",
  "l4d2_elite_si_core_jockey_jumper_subtype_chance": "1",
  "l4d2_elite_si_core_jockey_heroic_subtype_chance": "1",
  "l4d2_elite_si_core_charger_abnormal_subtype_chance": "1",
  "l4d2_elite_si_core_charger_action_subtype_chance": "1",
  "l4d2_elite_si_core_charger_steering_subtype_chance": "1",
  "l4d2_elite_si_core_charger_unstoppable_subtype_chance": "1",
  "l4d2_elite_si_core_tank_movement_subtype_chance": "1",
  "l4d2_elite_si_core_tank_abnormal_subtype_chance": "1",
  "l4d2_elite_si_core_tank_ignitor_subtype_chance": "1",
  "l4d2_elite_si_tank_ignitor_enable": "1",
  "l4d2_elite_si_tank_ignitor_fire_duration": "10.0",
  "l4d2_elite_si_tank_ignitor_rock_damage_bonus": "15.0",
  "l4d2_elite_si_core_tank_explosive_subtype_chance": "1",
  "l4d2_elite_si_tank_explosive_enable": "1",
  "l4d2_elite_si_tank_explosive_damage": "30.0",
  "l4d2_elite_si_tank_explosive_radius": "350.0",
  "l4d2_elite_si_tank_explosive_shake_amplitude": "16.0",
  "l4d2_elite_si_tank_explosive_shake_frequency": "1.5",
  "l4d2_elite_si_tank_explosive_shake_duration": "1.0",
  "l4d2_elite_si_tank_explosive_shake_radius": "600.0",
  "l4d2_elite_si_tank_explosive_direct_hit_bonus": "15.0",
  "l4d2_elite_si_core_boomer_flashbang_subtype_chance": "1",
  "l4d2_elite_si_core_smoker_force_subtype": "0",
  "l4d2_elite_si_core_boomer_force_subtype": "0",
  "l4d2_elite_si_charger_unstoppable_enable": "1",
  "l4d2_elite_si_charger_unstoppable_carry_duration": "1.2",
  "l4d2_elite_si_charger_unstoppable_charge_cooldown": "2.0",
  "l4d2_elite_si_charger_unstoppable_knockback_force": "300.0",
  "l4d2_elite_si_charger_unstoppable_knockback_up_force": "350.0",
  "l4d2_elite_si_hardsi_director_enable": "1",
  "l4d2_elite_si_hardsi_director_assault_interval": "2.0",
  "l4d2_elite_si_hardsi_smoker_enable": "1",
  "l4d2_elite_si_hardsi_boomer_enable": "1",
  "l4d2_elite_si_hardsi_boomer_bhop": "1",
  "l4d2_elite_si_hardsi_hunter_enable": "1",
  "l4d2_elite_si_hardsi_hunter_fast_pounce_distance": "1000",
  "l4d2_elite_si_hardsi_hunter_pounce_vertical_limit": "7.0",
  "l4d2_elite_si_hardsi_hunter_aim_offset_sensitivity": "30.0",
  "l4d2_elite_si_hardsi_hunter_straight_pounce_distance": "200",
  "l4d2_elite_si_hardsi_hunter_leap_away_block_enable": "1",
  "l4d2_elite_si_hunter_target_switch_enable": "1",
  "l4d2_elite_si_hunter_target_switch_check_interval": "0.2",
  "l4d2_elite_si_hunter_target_switch_release_delay": "0.1",
  "l4d2_elite_si_hunter_target_switch_retarget_range": "600.0",
  "l4d2_elite_si_hunter_target_switch_leap_speed": "800.0",
  "l4d2_elite_si_hunter_heroic_enable": "1",
  "l4d2_elite_si_hunter_heroic_explode_time": "6.0",
  "l4d2_elite_si_hunter_heroic_damage": "800.0",
  "l4d2_elite_si_hunter_heroic_radius": "400.0",
  "l4d2_elite_si_hardsi_spitter_enable": "1",
  "l4d2_elite_si_hardsi_spitter_bhop": "1",
  "l4d2_elite_si_hardsi_jockey_enable": "1",
  "l4d2_elite_si_hardsi_jockey_hop_distance": "500",
  "l4d2_elite_si_jockey_jumper_enable": "1",
  "l4d2_elite_si_jockey_jumper_force": "450.0",
  "l4d2_elite_si_jockey_jumper_time_min": "0.15",
  "l4d2_elite_si_jockey_jumper_time_max": "0.45",
  "l4d2_elite_si_jockey_heroic_enable": "1",
  "l4d2_elite_si_jockey_heroic_explode_time": "6.0",
  "l4d2_elite_si_jockey_heroic_damage": "800.0",
  "l4d2_elite_si_jockey_heroic_radius": "400.0",
  "l4d2_elite_si_jockey_heroic_survivor_damage": "800.0",
  "l4d2_elite_si_hardsi_charger_enable": "1",
  "l4d2_elite_si_hardsi_charger_bhop": "1",
  "l4d2_elite_si_hardsi_charger_charge_distance": "300",
  "l4d2_elite_si_hardsi_charger_health_threshold": "300",
  "l4d2_elite_si_hardsi_charger_aim_offset_sensitivity": "22.5",
  "l4d2_elite_si_hardsi_tank_enable": "1",
  "l4d2_elite_si_hardsi_tank_bhop": "1",
  "l4d2_elite_si_hardsi_tank_allow_rock": "1",
  "l4d2_elite_si_hardsi_tank_smart_rock_enable": "1",
  "l4d2_elite_si_hardsi_tank_smart_rock_range": "1200.0",
  "l4d2_elite_si_hardsi_tank_smart_rock_aim_offset": "22.5",
  "l4d2_elite_si_infected_movement_smoker_enable": "1",
  "l4d2_elite_si_infected_movement_smoker_mode": "2",
  "l4d2_elite_si_infected_movement_smoker_delay": "0.0",
  "l4d2_elite_si_infected_movement_smoker_speed": "250",
  "l4d2_elite_si_smoker_pull_weapon_drop_enable": "1",
  "l4d2_elite_si_smoker_toxic_gas_enable": "1",
  "l4d2_elite_si_smoker_toxic_gas_speed_multiplier": "1.2",
  "l4d2_elite_si_smoker_toxic_gas_cloud_cooldown": "10.0",
  "l4d2_elite_si_smoker_toxic_gas_cloud_duration": "12.0",
  "l4d2_elite_si_smoker_toxic_gas_cloud_radius": "230.0",
  "l4d2_elite_si_smoker_toxic_gas_damage_per_second": "10.0",
  "l4d2_elite_si_smoker_toxic_gas_damage_interval": "0.2",
  "l4d2_elite_si_smoker_toxic_gas_hint_enable": "1",
  "l4d2_elite_si_smoker_toxic_gas_hint_color": "80 80 80",
  "l4d2_elite_si_smoker_toxic_gas_hint_interval": "1.5",
  "l4d2_elite_si_smoker_ignitor_enable": "1",
  "l4d2_elite_si_smoker_ignitor_burn_duration": "8.0",
  "l4d2_elite_si_smoker_ignitor_burn_damage_per_second": "4.0",
  "l4d2_elite_si_smoker_ignitor_burn_interval": "0.5",
  "l4d2_elite_si_smoker_ignitor_death_fire_duration": "10.0",
  "l4d2_elite_si_smoker_ignitor_death_fire_radius": "180.0",
  "l4d2_elite_si_smoker_ignitor_death_fire_damage_per_second": "12.0",
  "l4d2_elite_si_smoker_ignitor_hint_enable": "1",
  "l4d2_elite_si_smoker_ignitor_hint_color": "255 140 40",
  "l4d2_elite_si_smoker_ignitor_hint_interval": "1.5",
  "l4d2_elite_si_infected_movement_spitter_enable": "1",
  "l4d2_elite_si_infected_movement_spitter_delay": "0.0",
  "l4d2_elite_si_infected_movement_spitter_speed": "250",
  "l4d2_elite_si_spitter_acid_pool_enable": "1",
  "l4d2_elite_si_spitter_acid_pool_speed_multiplier": "1.2",
  "l4d2_elite_si_spitter_acid_pool_trail_cooldown": "2.0",
  "l4d2_elite_si_spitter_acid_pool_jump_cooldown": "3.5",
  "l4d2_elite_si_spitter_acid_pool_melee_cooldown": "2.0",
  "l4d2_elite_si_spitter_acid_pool_approach_range": "900.0",
  "l4d2_elite_si_spitter_acid_pool_jump_range": "250.0",
  "l4d2_elite_si_spitter_acid_pool_trail_min_distance": "110.0",
  "l4d2_elite_si_spitter_sneaky_enable": "1",
  "l4d2_elite_si_spitter_sneaky_retreat_range": "300.0",
  "l4d2_elite_si_spitter_sneaky_retreat_speed_multiplier": "1.15",
  "l4d2_elite_si_spitter_sneaky_cloak_alpha": "102",
  "l4d2_elite_si_spitter_sneaky_cloak_duration": "5.0",
  "l4d2_elite_si_spitter_sneaky_cloak_cooldown": "7.0",
  "l4d2_elite_si_spitter_sneaky_shot_interval": "0.45",
  "l4d2_elite_si_spitter_sneaky_shot_spread_distance": "140.0",
  "l4d2_elite_si_spitter_sneaky_shot_range": "1400.0",
  "l4d2_elite_si_infected_movement_tank_enable": "1",
  "l4d2_elite_si_infected_movement_tank_delay": "0.0",
  "l4d2_elite_si_infected_movement_tank_speed": "250",
  "l4d2_elite_si_boomer_flashbang_enable": "1",
  "l4d2_elite_si_boomer_flashbang_sight_angle": "180.0",
  "l4d2_elite_si_boomer_flashbang_close_range": "1000.0",
  "l4d2_elite_si_boomer_flashbang_medium_range": "1500.0",
  "l4d2_elite_si_boomer_flashbang_far_range": "2000.0",
  "l4d2_elite_si_boomer_flashbang_close_duration": "4000",
  "l4d2_elite_si_boomer_flashbang_medium_duration": "2000",
  "l4d2_elite_si_boomer_flashbang_far_duration": "1500",
  "l4d2_elite_si_boomer_flashbang_distant_duration": "500",
  "l4d2_elite_si_boomer_flashbang_blocked_duration": "200",
  "l4d2_elite_si_boomer_flashbang_color": "127 235 212",
  "l4d2_elite_si_boomer_flashbang_alpha": "255",
  "l4d2_elite_si_boomer_leaker_enable": "1",
  "l4d2_elite_si_boomer_leaker_approach_range": "900.0",
  "l4d2_elite_si_boomer_leaker_prepare_range": "170.0",
  "l4d2_elite_si_boomer_leaker_prepare_duration": "2.5",
  "l4d2_elite_si_boomer_leaker_speed_multiplier": "1.12",
  "l4d2_elite_si_boomer_leaker_fire_patch_duration": "10.0",
  "l4d2_elite_si_boomer_leaker_fire_patch_radius": "180.0",
  "l4d2_elite_si_boomer_leaker_fire_patch_damage_per_second": "12.0",
  "l4d2_elite_si_boomer_leaker_fire_damage_interval": "0.5"
 }
};
