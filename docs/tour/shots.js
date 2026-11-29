// Written by scripts/capture_tour.cjs: the screen each tour screenshot shows and where its pins sit (percent of the image).
window.TOUR_SHOTS = {
 "version": "3.3.8",
 "width": 1440,
 "height": 900,
 "shots": {
  "this-server": {
   "screen": "Discovery → This server",
   "sha256": "ae00246bd1eb90dafbfa2083d7cd40c193638f73916153aac1c86a8e81767a89",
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
   "sha256": "656fc0592921ba62362f03039f90200380785d37521701272e655bfe2711cfe2",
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
   "sha256": "c0fc46f6f9aab9fbac0aeeeb6866c22e24b97233f5f4ece1cf991c459f28ba64",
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
   "sha256": "c2a1536eba5695082094f7db05462a75d71ceb28a863101d794e22c1bfaab022",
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
   "sha256": "8345022c10cbb9f91a369070566c40036bb72bdc2501313b4b9606b653618f42",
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
   "sha256": "6a8f061d5a5553501251054a24f5f64edce0449d317b2ae4248a93f88d3d20aa",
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
   "sha256": "40081a738c686fb6c0ce1b791f2a10169cfae01f004728b440741e2bd222612e",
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
   "sha256": "156a4a92bbf043ce5a6ee3af15cb65fb1b4b12eb6f3a5cc09962fd3972541f0b",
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
     59.9
    ],
    [
     19.5,
     63
    ],
    [
     21.7,
     74.4
    ]
   ]
  },
  "new-migration-review": {
   "screen": "Migration and replication → New migration",
   "sha256": "6740b706838cf1fa572a7b21bcecc33171fb1216e4ee58624b3f582de61d08dd",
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
     43.1
    ],
    [
     21.7,
     66.2
    ],
    [
     19.5,
     73.1
    ]
   ]
  },
  "new-migration-status": {
   "screen": "Migration and replication → New migration",
   "sha256": "05345f83fb2245541ef12da7d18fdda86fdc301e5db72375dea28ee3bc905163",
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
   "sha256": "fa6287891243443c6bfa0d7032ed1592dae1746ccda900d2535935632a088d9d",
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
   "sha256": "1a77765e259c6ae4d712ddca3dbe92a4a3325f24faeaa1756f77eaea5d8934f3",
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
   "sha256": "5e56fc6433ff7da4b31fe2fe7b1e6eea6d9b9c61df30e0b5a58b566e68dde6de",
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
   "sha256": "b481c60823b7d731cc3b54d694d3b9fa74e6c466b5dbf7a9cb45641e15b719e2",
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
     41.7
    ],
    [
     22.4,
     48.8
    ],
    [
     22.4,
     70.4
    ]
   ]
  },
  "move-vms": {
   "screen": "Migration and replication → Move VMs",
   "sha256": "35d468eb291f92238514e16687f9d2cd8df2c7e574a81fa210bcb6208d8f0270",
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
   "sha256": "d96cb28b07a5d7441eeb840ecded72ec69b8bf7ccc7cf6dd88d127f601d9af21",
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
   "sha256": "04cedfa24aa627d941eb1a17cedf13ea0790c74936bdfb64f4f7375036755a09",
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
   "sha256": "49dfbd2ab8b23609852b56eb9de1e3c87297833b0c75a2cc2754b46978aaea19",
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
   "sha256": "33b8472be85d8458586cc94b876922e07f6cf2cc018f2ce804298d584fead71d",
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
   "sha256": "bb4d840058a5f223c69ff1207cdbe405feaff8ab2e51df52bcb711e8d39d6417",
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
   "sha256": "10375e0252e46c49e04e4cbdff9ef640a5b3b0adfd9898615e5496036c5fd760",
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
   "sha256": "dfce179b4f7f6c229320e0f153e75d5331f55dfdb0c7d9ffe080b2332ef15486",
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
   "sha256": "71c3f7144fdbc3641f28b1c3b880006ea17cc2faa21273283f5855135d49ac84",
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
   "sha256": "c1cd9d5e7292fc08d55bfb22f52489dda8c7fe06560ad01600cb447335137570",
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
   "sha256": "6cf35d188364d50889a964c3ac5fbba416cc3d147fa0a0f175ac0994aeb1115a",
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
   "sha256": "102e157411517286c68b7b65db1606de6335f4876dad49a9900dd7a50c56640f",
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
  }
 }
};
