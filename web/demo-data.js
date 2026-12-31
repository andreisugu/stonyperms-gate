window.STONYPERMS_DEMO = {
  editor: {
    token: "demo",
    metadata: {
      commandAlias: "sp",
      actor: "DemoAdmin",
      targetType: "group",
      target: "vip",
      time: Date.now(),
      expiresAt: Date.now() + 7200000,
      defaultGroup: "default",
      revision: 42,
      liveSave: false,
      pluginVersion: "0.5.0"
    },
    tracks: [
      { name: "donors", groups: ["vip", "vipplus"] },
      { name: "staff", groups: ["helper", "mod", "admin", "operator"] }
    ],
    groups: [
      {
        name: "operator", displayName: "Operator", weight: 110,
        parents: [{ group: "admin" }],
        nodes: [{ key: "*", value: true }],
        prefixes: [{ priority: 110, value: "&4[OP] " }]
      },
      {
        name: "admin", displayName: "Admin", weight: 100,
        parents: [{ group: "mod" }],
        nodes: [
          { key: "stonyperms.*", value: true },
          { key: "gate.*", value: true },
          { key: "bettertab.admin", value: true }
        ],
        prefixes: [{ priority: 100, value: "&c[Admin] " }]
      },
      {
        name: "mod", displayName: "Mod", weight: 80,
        parents: [{ group: "helper" }],
        nodes: [
          { key: "minecraft.command.kick", value: true },
          { key: "minecraft.command.ban", value: true },
          { key: "gate.command.send", value: true }
        ],
        prefixes: [{ priority: 80, value: "&9[Mod] " }]
      },
      {
        name: "helper", displayName: "Helper", weight: 70,
        parents: [{ group: "vipplus" }],
        nodes: [
          { key: "gate.command.find", value: true },
          { key: "stonyperms.check", value: true }
        ],
        prefixes: [{ priority: 70, value: "&b[Helper] " }]
      },
      {
        name: "vipplus", displayName: "VIP+", weight: 40,
        parents: [{ group: "vip" }],
        nodes: [
          { key: "essentials.nick", value: true },
          { key: "skinschanger.url", value: true }
        ],
        prefixes: [{ priority: 40, value: "&a[VIP+] " }]
      },
      {
        name: "vip", displayName: "VIP", weight: 30,
        parents: [{ group: "default" }],
        nodes: [
          { key: "essentials.fly", value: true, contexts: { server: "hub" } },
          { key: "essentials.back", value: true },
          { key: "skinschanger.use", value: true }
        ],
        prefixes: [{ priority: 0, value: "&3[VIP] " }]
      },
      {
        name: "default", displayName: "default", weight: 10,
        parents: [],
        nodes: [
          { key: "gate.command.server", value: true },
          { key: "gate.command.glist", value: true },
          { key: "gate.command.ping", value: true }
        ],
        prefixes: [{ priority: 0, value: "&7" }]
      }
    ],
    users: [
      { uuid: "00000000-0000-4000-8000-000000000001", username: "DemoAdmin", primaryGroup: "operator", parents: [{ group: "operator" }], nodes: [] },
      { uuid: "00000000-0000-4000-8000-000000000002", username: "DemoModerator", primaryGroup: "admin", parents: [{ group: "admin" }], nodes: [] },
      { uuid: "00000000-0000-4000-8000-000000000003", username: "DemoBuilder", primaryGroup: "mod", parents: [{ group: "mod" }], nodes: [] },
      { uuid: "00000000-0000-4000-8000-000000000004", username: "DemoHelper", primaryGroup: "helper", parents: [{ group: "helper" }], nodes: [] },
      { uuid: "00000000-0000-4000-8000-000000000005", username: "DemoUser", primaryGroup: "mod", parents: [{ group: "mod" }], nodes: [{ key: "essentials.fly", value: true, contexts: { server: "survival" } }] },
      { uuid: "00000000-0000-4000-8000-000000000006", username: "DemoVIP", primaryGroup: "vip", parents: [{ group: "vip" }], nodes: [] },
      { uuid: "00000000-0000-4000-8000-000000000007", username: "DemoPlayer", primaryGroup: "default", parents: [{ group: "default" }], nodes: [] }
    ],
    knownPermissions: [
      "*", "bettertab.admin", "bettertab.info", "bettertab.name", "bettertab.name.color",
      "bettertab.reload", "bettertab.reset", "bettertab.toggle",
      "bukkit.broadcast", "bukkit.broadcast.admin", "bukkit.broadcast.user",
      "bukkit.command.help", "bukkit.command.plugins", "bukkit.command.reload", "bukkit.command.version",
      "discord4gate.admin", "discord4gate.discord", "discord4gate.reload", "discord4gate.status",
      "essentials.back", "essentials.fly", "essentials.home", "essentials.nick", "essentials.tpa",
      "gate.*", "gate.command.alert", "gate.command.find", "gate.command.glist", "gate.command.ping", "gate.command.send", "gate.command.server",
      "hybridforwarding.admin", "hybridforwarding.reload",
      "minecraft.command.ban", "minecraft.command.gamemode", "minecraft.command.kick", "minecraft.command.teleport",
      "simplewhitelist.add", "simplewhitelist.admin", "simplewhitelist.bypass", "simplewhitelist.list", "simplewhitelist.reload", "simplewhitelist.remove",
      "skinschanger.admin", "skinschanger.set", "skinschanger.url", "skinschanger.use",
      "smartlimbo.admin", "smartlimbo.bypass", "smartlimbo.queue", "smartlimbo.status",
      "stonyperms.*", "stonyperms.admin", "stonyperms.applyedits", "stonyperms.check", "stonyperms.creategroup",
      "stonyperms.createtrack", "stonyperms.deletegroup", "stonyperms.deletetrack", "stonyperms.editor",
      "stonyperms.group", "stonyperms.info", "stonyperms.listgroups", "stonyperms.listtracks", "stonyperms.log",
      "stonyperms.sync", "stonyperms.track", "stonyperms.tree", "stonyperms.use", "stonyperms.user", "stonyperms.verbose",
      "stonyperms.bridge.admin", "stonyperms.bridge.applyedits", "stonyperms.bridge.editor", "stonyperms.bridge.info", "stonyperms.bridge.sync", "stonyperms.bridge.tree"
    ],
    potentialContexts: {
      server: ["hub", "lobby", "survival", "creative"],
      world: ["world", "world_nether", "world_the_end", "hub"]
    }
  },
  verbose: {
    token: "demo",
    metadata: {
      uploadedBy: "Console",
      commandAlias: "sp",
      startTime: Date.now() - 10000,
      endTime: Date.now(),
      durationMs: 10000,
      totalCount: 16,
      shownCount: 16,
      filter: "any",
      truncated: false
    },
    entries: [
      { subject: "DemoAdmin", permission: "stonyperms.user.info", result: "true", source: "group:operator (*)", origin: "stonyperms", stackTrace: ["stonyperms-gate/command.HandleUser (user.go:42)", "stonyperms-gate/command.dispatchCommand (command.go:154)"], timestamp: Date.now() - 9500 },
      { subject: "DemoUser", permission: "stonyperms.editor", result: "false", source: "default:none", origin: "stonyperms", stackTrace: ["stonyperms-gate/command.HandleEditor (editor.go:26)", "stonyperms-gate/command.dispatchCommand (command.go:171)"], timestamp: Date.now() - 8800 },
      { subject: "DemoUser", permission: "gate.command.send", result: "true", source: "group:mod", origin: "gate", stackTrace: ["gate/command.SendCommand (send.go:58)", "brigodier/CommandDispatcher.Execute (dispatcher.go:219)"], timestamp: Date.now() - 8100 },
      { subject: "DemoVIP", permission: "essentials.fly", result: "true", source: "group:vip (server=hub)", origin: "EssentialsX", stackTrace: ["com.earth2me.essentials.commands.Commandfly.run(Commandfly.java:42)", "com.earth2me.essentials.commands.EssentialsCommand.run(EssentialsCommand.java:181)", "com.earth2me.essentials.Essentials.onCommandEssentials(Essentials.java:742)"], timestamp: Date.now() - 7400 },
      { subject: "DemoVIP", permission: "stonyperms.track.info", result: "undefined", source: "none", origin: "stonyperms", stackTrace: ["stonyperms-gate/command.HandleTrack (track.go:31)"], timestamp: Date.now() - 6900 },
      { subject: "DemoPlayer", permission: "gate.command.server", result: "true", source: "group:default", origin: "gate", stackTrace: ["gate/command.ServerCommand (server.go:64)", "brigodier/CommandDispatcher.Execute (dispatcher.go:219)"], timestamp: Date.now() - 6200 },
      { subject: "DemoPlayer", permission: "stonyperms.admin", result: "false", source: "none", origin: "stonyperms", stackTrace: ["stonyperms-gate/command.checkPerm (command.go:118)"], timestamp: Date.now() - 5500 },
      { subject: "Console", permission: "stonyperms.log.recent", result: "true", source: "console", origin: "stonyperms", stackTrace: ["stonyperms-gate/command.HandleLogDispatch (log.go:28)"], timestamp: Date.now() - 4800 },
      { subject: "Console", permission: "stonyperms.sync", result: "true", source: "console", origin: "stonyperms", stackTrace: ["stonyperms-gate/command.HandleSync (general.go:74)"], timestamp: Date.now() - 4100 },
      { subject: "Console", permission: "stonyperms.tree", result: "true", source: "console", origin: "stonyperms", stackTrace: ["stonyperms-gate/command.HandleTree (editor.go:104)"], timestamp: Date.now() - 3200 },
      { subject: "DemoPlayer", permission: "skinschanger.url", result: "undefined", source: "none", origin: "skinschanger", stackTrace: ["skinschanger/plugin.handleSkinCommand (commands.go:93)", "brigodier/CommandDispatcher.Execute (dispatcher.go:219)"], timestamp: Date.now() - 2500 },
      { subject: "DemoUser", permission: "minecraft.command.kick", result: "true", source: "group:mod", origin: "minecraft", stackTrace: ["net.minecraft.server.commands.KickCommand.lambda$register$0(KickCommand.java:36)", "com.mojang.brigadier.tree.CommandNode.canUse(CommandNode.java:78)"], timestamp: Date.now() - 1900 },
      { subject: "DemoVIP", permission: "bettertab.admin", result: "false", source: "none", origin: "bettertab", stackTrace: ["bettertab/plugin.onTabCommand (tab.go:118)"], timestamp: Date.now() - 1200 },
      { subject: "Console", permission: "stonyperms.applyedits", result: "true", source: "console", origin: "stonyperms", stackTrace: ["stonyperms-gate/command.HandleApplyEdits (editor.go:54)"], timestamp: Date.now() - 700 },
      { subject: "DemoPlayer", permission: "gate.command.ping", result: "true", source: "group:default", origin: "gate", stackTrace: ["gate/command.PingCommand (ping.go:29)"], timestamp: Date.now() - 400 },
      { subject: "DemoUser", permission: "stonyperms.verbose", result: "false", source: "none", origin: "stonyperms", stackTrace: ["stonyperms-gate/command.HandleVerbose (verbose.go:19)"], timestamp: Date.now() - 100 }
    ]
  },
  tree: {
    token: "demo",
    metadata: {
      uploadedBy: "Console",
      commandAlias: "sp",
      time: Date.now(),
      root: ".",
      count: 64,
      targetUsername: "DemoVIP",
      targetUuid: "00000000-0000-4000-8000-000000000006"
    },
    permissions: [],
    results: {}
  }
};
window.STONYPERMS_DEMO.tree.permissions = window.STONYPERMS_DEMO.editor.knownPermissions.slice();
window.STONYPERMS_DEMO.tree.metadata.count = window.STONYPERMS_DEMO.tree.permissions.length;
window.STONYPERMS_DEMO.tree.results = Object.fromEntries(
  window.STONYPERMS_DEMO.tree.permissions.map(p => {
    if (["essentials.fly", "essentials.back", "skinschanger.use", "gate.command.server", "gate.command.glist", "gate.command.ping"].includes(p)) {
      return [p, "true"];
    }
    if (["stonyperms.admin", "bettertab.admin", "minecraft.command.ban"].includes(p)) {
      return [p, "false"];
    }
    return [p, "undefined"];
  })
);
