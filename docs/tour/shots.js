// Written by scripts/capture_tour.cjs: the screen each tour screenshot shows and where its pins sit (percent of the image).
window.TOUR_SHOTS = {
 "version": "3.3.11",
 "width": 1440,
 "height": 900,
 "shots": {
  "this-server": {
   "screen": "Discovery → This server",
   "sha256": "5b9b5fe4b5b64667cb0f7b3d0ad1cdd091b1e4ec039cae150b8b9191763f26b7",
   "selectors": [
    "#discoveryNav [data-tool=\"server\"]",
    "#outputPath",
    "#presetMaximum",
    "#scopeSearch",
    "#inventoryCategories .category-group-head",
    "#startButton"
   ],
   "pins": [
    [
     3.9,
     14.2
    ],
    [
     39.5,
     23.3
    ],
    [
     39.5,
     36.5
    ],
    [
     45.2,
     44.5
    ],
    [
     40.3,
     55.7
    ],
    [
     87.5,
     93.4
    ]
   ]
  },
  "server-report": {
   "screen": "Server report (HTML, also Word and text)",
   "sha256": "292eb9ea839eabaf2fdcd40ac97fe940a2d747c6ae6a68c370949c186c03f2b3",
   "selectors": [
    ".profile-card",
    ".health-card",
    ".metric-has-link",
    ".attention",
    "#report-search-input"
   ],
   "pins": [
    [
     22.5,
     31.6
    ],
    [
     71.5,
     31.6
    ],
    [
     22.5,
     79
    ],
    [
     22.5,
     89.9
    ],
    [
     76.1,
     5.9
    ]
   ]
  },
  "restore-package": {
   "screen": "Restore",
   "sha256": "eeaea9a7ac0f26094990b1c6f12e5dc67964445334fe51a4de3ff107bf09cfb5",
   "selectors": [
    "#restoreWhat",
    "#restoreMismatch",
    "#restoreIntegrityNotice",
    "#restoreChanges",
    "#restoreReviewButton"
   ],
   "pins": [
    [
     4.9,
     31.3
    ],
    [
     4.9,
     53.9
    ],
    [
     4.9,
     58.3
    ],
    [
     5.6,
     72.4
    ],
    [
     87.5,
     93.4
    ]
   ]
  },
  "restore-live": {
   "screen": "Restore",
   "sha256": "2a627086f07ff90dc7b581e24e1d484443acc7dcf1192dcc191f5ef2c145ec63",
   "selectors": [
    "#rlOld",
    "#rlLook",
    "#restoreCats",
    "#rlRead"
   ],
   "pins": [
    [
     5.6,
     26.4
    ],
    [
     4.9,
     33.7
    ],
    [
     5.6,
     44.9
    ],
    [
     4.9,
     65.2
    ]
   ]
  },
  "vmware-host": {
   "screen": "Discovery → VMware and Hyper-V",
   "sha256": "19a041350f2904a737a083a890b4d9bd082d6e76d95f2d376b4c2ce117f5ba6c",
   "selectors": [
    "#vmInvTree",
    "#vmObjTabs",
    "#vmDrawerBody",
    "#vmTargetSelect"
   ],
   "pins": [
    [
     21.8,
     66.8
    ],
    [
     40.9,
     62.4
    ],
    [
     40.1,
     66.7
    ],
    [
     87.5,
     21.5
    ]
   ]
  },
  "vmware-vm": {
   "screen": "Discovery → VMware and Hyper-V",
   "sha256": "64eb283d3211324c7075a214fffb02a5f7610ac96a0026a86a0d9fa6942ba8a2",
   "selectors": [
    "#vmDrawerTitle",
    "#vmObjTabs",
    "#vmMoveLinkButton"
   ],
   "pins": [
    [
     41.7,
     56.6
    ],
    [
     40.9,
     62.4
    ],
    [
     73,
     56.6
    ]
   ]
  },
  "vmware-readiness": {
   "screen": "Discovery → VMware and Hyper-V",
   "sha256": "da4d33f2436d4fff5e4b84a71ffd1f3eb7295fc5d93440757fc31a44a2ad582b",
   "selectors": [
    "#vmCountBlocked",
    "#vmNwScopeButton",
    "#vmOpenReportDocx",
    "#vmListBulk",
    "#vmTableBody td.vm-reasons"
   ],
   "pins": [
    [
     38.8,
     27.7
    ],
    [
     57.9,
     37.4
    ],
    [
     86.6,
     37.4
    ],
    [
     40.9,
     52.7
    ],
    [
     78.2,
     67.9
    ]
   ]
  },
  "vmware-report": {
   "screen": "Readiness report (HTML, also Word and PDF)",
   "sha256": "9e75022a3e84dc264c67fd0f81b29c7fb0af06421cf3519e421cc50a7cba6163",
   "selectors": [
    "nav.side",
    ".tile",
    "h3@@Readiness by target"
   ],
   "pins": [
    [
     2.8,
     10.5
    ],
    [
     24.4,
     35.4
    ],
    [
     25.6,
     51.5
    ]
   ]
  },
  "new-migration": {
   "screen": "Migration and replication → New migration",
   "sha256": "8e8494a3bfb16ab38800fdf3663ec97f39fe85ef0ec73e21ec0fc14ff28233c8",
   "selectors": [
    "#nwStepper",
    "#nwHere",
    "[data-nw-source=\"vms\"]",
    "#nwVmList",
    "#nwVmOff",
    "#nwNext"
   ],
   "pins": [
    [
     21.7,
     20.8
    ],
    [
     21.7,
     31.1
    ],
    [
     21.7,
     40.3
    ],
    [
     21.7,
     62.7
    ],
    [
     21.8,
     81.6
    ],
    [
     87.4,
     92.8
    ]
   ]
  },
  "new-migration-how": {
   "screen": "Migration and replication → New migration",
   "sha256": "b192ba6941df165b0bff5bc52e0b8504214c7950e24ceef8f70d595e0b2f8901",
   "selectors": [
    "#nwStepper",
    "[data-nw-method]",
    "#nwMarkSource",
    "#nwFixUp",
    "#nwGaUser"
   ],
   "pins": [
    [
     21.7,
     21
    ],
    [
     21.7,
     29.5
    ],
    [
     19.5,
     68
    ],
    [
     19.5,
     71.1
    ],
    [
     21.7,
     82.5
    ]
   ]
  },
  "new-migration-review": {
   "screen": "Migration and replication → New migration",
   "sha256": "dce9615a8c7bb423ab6deacf24974f8c46862aa54d1ba88ac06edb6bff37ca8c",
   "selectors": [
    "#nwStep h3, #nwStep h2",
    "#nwStep *@@Checks",
    "#pfNwPanel",
    "#nwConfirmTick"
   ],
   "pins": [
    [
     21.7,
     25.1
    ],
    [
     21.7,
     44.8
    ],
    [
     21.7,
     67.9
    ],
    [
     19.5,
     74.8
    ]
   ]
  },
  "new-migration-status": {
   "screen": "Migration and replication → New migration",
   "sha256": "bb251ec29d972a864140b1a93fdca4ff71ac26b51382252b00192708640a16cb",
   "selectors": [
    "#nwStepper",
    "#nwStep .vm-tile, #nwStep [data-nw-filter]",
    "#nwStep [data-nw-wave], #nwStep [data-nw-pickwave]",
    "#nwStep table, #nwStep .mp-rows",
    "#nwStep button@@Open in All servers",
    "#nwStep *@@I understand the selected VMs are shut down"
   ],
   "pins": [
    [
     21.7,
     21
    ],
    [
     21.7,
     30.8
    ],
    [
     30.6,
     38
    ],
    [
     21.8,
     42.5
    ],
    [
     75.2,
     25.7
    ],
    [
     23.2,
     65.5
    ]
   ]
  },
  "migration-plans": {
   "screen": "Migration and replication → Migration plans",
   "sha256": "83f31290529a76ed3f1a01702efcd2216a32acca7f5297dae0cc3f1da3248a68",
   "selectors": [
    "#mpDetailSettings",
    "#mpSummary",
    "#mpRows .mp-track, #mpRows td:nth-child(4)",
    "#mpRows *@@Changed blocks through VDDK",
    "#mpRows *@@Fixed up:",
    "#mpRows button@@Log"
   ],
   "pins": [
    [
     21.7,
     35.7
    ],
    [
     21.7,
     40
    ],
    [
     45.2,
     55.3
    ],
    [
     74.8,
     55.7
    ],
    [
     46.2,
     59.7
    ],
    [
     51.7,
     68.7
    ]
   ]
  },
  "migration-plans-waves": {
   "screen": "Migration and replication → Migration plans",
   "sha256": "1f5b5c50438bfaddd378bb571b0edcc540620757c130c00f102f004130b0c4f6",
   "selectors": [
    "#mpGoTitle",
    "#mpGoRows *@@I tested these",
    "#mpGoRows button",
    "#mpCutAt",
    "#mpConfirmTick"
   ],
   "pins": [
    [
     22.4,
     50.4
    ],
    [
     58.8,
     63.1
    ],
    [
     22.9,
     70.2
    ],
    [
     22.4,
     86.7
    ],
    [
     32.6,
     86.8
    ]
   ]
  },
  "plan-rolling": {
   "screen": "Migration and replication → Plan and runbook",
   "sha256": "43317f741c7f3708a715ff8038f8f0ed607b6b87a3fab0cc95493d3197e383c3",
   "selectors": [
    "#vmCapAuto",
    "#vmSuggestStages",
    "#vmStages select",
    "#vmStages *@@VMware hosts left once",
    "#vmStages *@@Hyper-V nodes after the wave"
   ],
   "pins": [
    [
     20.2,
     33.5
    ],
    [
     22.5,
     55.3
    ],
    [
     35.1,
     61.6
    ],
    [
     23.4,
     66.2
    ],
    [
     61.8,
     66.2
    ]
   ]
  },
  "hvbuild": {
   "screen": "Migration and replication → Build Hyper-V hosts",
   "sha256": "eaa7f8b423e88e20f4466a01c353c824b1b05ba8a3420c1f68774744dba3a45a",
   "selectors": [
    "#hbModeNew",
    "#hbSourceCluster",
    "#hbEditor *@@What the VMware data says",
    "#hbEditor *@@Node 1 (replaces"
   ],
   "pins": [
    [
     20.7,
     32.6
    ],
    [
     22.4,
     43.4
    ],
    [
     22.4,
     50.5
    ],
    [
     22.4,
     72.1
    ]
   ]
  },
  "move-vms": {
   "screen": "Migration and replication → Move VMs",
   "sha256": "9f05458d7b9b04e616cef5646a8edc67e49f390cd8503e3f77575db7d15f43af",
   "selectors": [
    "#vmPrepareButton",
    "#vmMove button@@This computer is the Hyper-V host",
    "#vmMovePlanButton",
    "#vmMove button@@Cluster Shared Volume",
    "#vmMoveFolder"
   ],
   "pins": [
    [
     40.9,
     38.5
    ],
    [
     40.9,
     48.6
    ],
    [
     81.3,
     54.8
    ],
    [
     40.9,
     69.4
    ],
    [
     40.9,
     74.9
    ]
   ]
  },
  "replicate": {
   "screen": "Migration and replication → Replicate servers",
   "sha256": "f02308d0df46544f9a58254b605e4c82f6b27ab2d003c4c7e3e000dbc8d6f1c0",
   "selectors": [
    "#rpSummary",
    "#rpPlatform",
    "#rpReceiverLink",
    "#rpAlertsTitle",
    "#rpRunbook",
    "#rpAgents *@@Initial copy complete"
   ],
   "pins": [
    [
     21.7,
     23.5
    ],
    [
     22.4,
     37.8
    ],
    [
     56.7,
     32.9
    ],
    [
     65.7,
     29.9
    ],
    [
     21.7,
     79.6
    ],
    [
     34.7,
     95.6
    ]
   ]
  },
  "sql": {
   "screen": "Migration and replication → Move SQL databases",
   "sha256": "f77f9f568658a413aa11db017c62466e78bc90277c570ae3d728dbcf7778d443",
   "selectors": [
    "#sqPlans *@@Finance SQL to SQL22",
    "#sqPlans *@@Log shipping",
    "#sqPlans button@@Test",
    "#sqPlans button@@Move the alias now",
    "#sqPlans *@@Created 14 logins",
    "#sqPlans button@@Roll back"
   ],
   "pins": [
    [
     22.4,
     22.6
    ],
    [
     29.8,
     34.7
    ],
    [
     28.5,
     46.6
    ],
    [
     54.9,
     53.9
    ],
    [
     22.4,
     56.6
    ],
    [
     83,
     49.7
    ]
   ]
  },
  "dc": {
   "screen": "Migration and replication → Move a domain controller",
   "sha256": "e16b6091baf2d076957cd706bf778bafa81b7fa881b164136c488e0dd2602fcf",
   "selectors": [
    "#dcPlans *@@Build the new DC",
    "#dcPlans *@@Move the roles",
    "#dcPlans *@@Retire the old DC",
    "#dcPlans button@@Check the domain",
    "#dcPlans select",
    "#dcPlans button@@Roll back"
   ],
   "pins": [
    [
     22.8,
     25.5
    ],
    [
     48.7,
     25.5
    ],
    [
     74.8,
     25.5
    ],
    [
     22.4,
     50.9
    ],
    [
     22.4,
     54.5
    ],
    [
     45.7,
     58.7
    ]
   ]
  },
  "shares": {
   "screen": "Migration and replication → Move file shares",
   "sha256": "1c13a7ae8676a4bcea68ff24a005998a18e55c923cc2b3a29a607c82d5d91f49",
   "selectors": [
    "#migrateParent",
    "#migrateShares input[type=text]",
    "#migrateShares *@@Allow overwrite",
    "#migrateShares *@@Permissions name local accounts",
    "#migrateShares *@@3,821 files"
   ],
   "pins": [
    [
     22.5,
     25.1
    ],
    [
     24.3,
     36.1
    ],
    [
     25.8,
     39.1
    ],
    [
     25.1,
     71.6
    ],
    [
     31.5,
     73.8
    ]
   ]
  },
  "convert": {
   "screen": "Migration and replication → Convert disk images",
   "sha256": "04173f71cfa3091397881550edb3b7e728478f10d8a68cd259635851c996a2f5",
   "selectors": [
    "#cvLocal",
    "#cvInfo",
    "#cvFormats",
    "#cvVerify",
    "#cvFixSummary",
    "#cvSendSummary"
   ],
   "pins": [
    [
     86.5,
     23.2
    ],
    [
     21.7,
     28.8
    ],
    [
     21.7,
     37.7
    ],
    [
     19.7,
     56.2
    ],
    [
     39.2,
     62.4
    ],
    [
     35.2,
     67.1
    ]
   ]
  },
  "all-servers": {
   "screen": "Migration and replication → All jobs and servers",
   "sha256": "af198bc2718618188d35e808363dff0fccf0cae85e76f627ceb114a2d846bad4",
   "selectors": [
    "#asSummary",
    "#asMethod",
    "#asActions",
    "#asRows *@@Seeded and kept in sync",
    "#asRows button@@Open plan"
   ],
   "pins": [
    [
     21.7,
     28
    ],
    [
     55.2,
     32.8
    ],
    [
     21.7,
     36.2
    ],
    [
     35.3,
     64.6
    ],
    [
     84.5,
     45.8
    ]
   ]
  },
  "rollback": {
   "screen": "Migration and replication → Roll back",
   "sha256": "9f5fc93a975678fcd179db5b2b066f15180d1f76b2d5ee053a72edba777ef8ad",
   "selectors": [
    "#rbList *@@Can be rolled back",
    "#rbList button@@Roll back",
    "#rbMethod"
   ],
   "pins": [
    [
     26.1,
     30.6
    ],
    [
     22.4,
     37.8
    ],
    [
     29.5,
     45.5
    ]
   ]
  },
  "rollback-dialog": {
   "screen": "Roll back PRINT01",
   "sha256": "4627493588ba17abcbcf30a0e61132ffc8d2bf6fe5eb391cc0ebb8779176c0a8",
   "selectors": [
    "#rbDialogData",
    "#rbDialogSteps",
    "#rbTurnOff",
    "#rbConfirmTick"
   ],
   "pins": [
    [
     31.5,
     34
    ],
    [
     31.5,
     43.8
    ],
    [
     29.2,
     56.8
    ],
    [
     29.2,
     64.3
    ]
   ]
  },
  "console": {
   "screen": "VM consoles",
   "sha256": "d4a08d959f9c90421d024c1529f65c73f85b5ad9b875e2ff3a980dae94862a9c",
   "selectors": [
    "#consoleDialog button@@Ctrl+Alt+Del",
    "#cnPasteButton",
    "#cnClipButton",
    "#cnFilesButton",
    "#cnNative",
    "#cnInfoButton"
   ],
   "pins": [
    [
     3.2,
     6.5
    ],
    [
     20.5,
     6.5
    ],
    [
     26.4,
     6.5
    ],
    [
     30.1,
     6.5
    ],
    [
     46,
     6.5
    ],
    [
     57.5,
     6.5
    ]
   ]
  },
  "settings-production": {
   "screen": "Help → Settings",
   "sha256": "ee14308ce4591822a35f5d3d2fce4e39feb58c7bc1798f568986353b10fdc6ba",
   "selectors": [
    "#cfmStyleTick",
    "#pgReservePct",
    "#pgStopPct",
    "#pgMaxCopies",
    "#pgBizMbps"
   ],
   "pins": [
    [
     34.2,
     12.9
    ],
    [
     35.7,
     56.3
    ],
    [
     35.7,
     65.7
    ],
    [
     58.9,
     65.4
    ],
    [
     35.7,
     86.8
    ]
   ]
  },
  "about": {
   "screen": "Help → About and updates",
   "sha256": "1dfa6c91c9f0cf8d595e45248981f099c48514c3b481a540158ff0c7e6430e45",
   "selectors": [
    "#aboutUpdate",
    "#updateCheckButton",
    "#aboutChannel"
   ],
   "pins": [
    [
     35.7,
     49.5
    ],
    [
     35.7,
     55
    ],
    [
     35.7,
     58.6
    ]
   ]
  },
  "hyperv-utilization": {
   "screen": "Discovery → VMware and Hyper-V",
   "sha256": "d92ecc97b75e3dec88a3e883ad8d6da2ac85a376cc9c49bd8aeb7d2507543286",
   "selectors": [
    "#vmInvTree li.vm-inv-conn",
    "#hvuData [data-hvu-tile=\"cpu\"]",
    "#hvuHosts"
   ],
   "pins": [
    [
     21.8,
     56.6
    ],
    [
     40.9,
     40.9
    ],
    [
     40.9,
     65
    ]
   ]
  },
  "vmware-utilization": {
   "screen": "Discovery → VMware and Hyper-V",
   "sha256": "69296d3224af4a4fc29f84dfe6ed3457965a9106671783c70af982950e48d213",
   "selectors": [
    "#hvuData [data-hvu-tile=\"cpu\"]",
    "#hvuHosts",
    "#hvuStatus"
   ],
   "pins": [
    [
     40.9,
     40.9
    ],
    [
     40.9,
     65
    ],
    [
     40.9,
     36.7
    ]
   ]
  }
 }
};
