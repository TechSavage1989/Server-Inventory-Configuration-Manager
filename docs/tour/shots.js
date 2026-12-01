// Written by scripts/capture_tour.cjs: the screen each tour screenshot shows and where its pins sit (percent of the image).
window.TOUR_SHOTS = {
 "version": "3.4.17",
 "width": 1440,
 "height": 900,
 "shots": {
  "this-server": {
   "screen": "Discovery → This server",
   "sha256": "f9d11c175635f5771e6a8b5b032c5bcdc87218edd843c60af15dc6f6c31250f3",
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
     18.8
    ],
    [
     39.5,
     32
    ],
    [
     45.2,
     40
    ],
    [
     40.3,
     51.2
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
   "sha256": "ded16b2b74898182998011b8fdef68912455d38a4701dbce05f274a6c6737dfe",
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
     28.9
    ],
    [
     4.9,
     51.4
    ],
    [
     4.9,
     55.8
    ],
    [
     5.6,
     69.9
    ],
    [
     87.5,
     93.4
    ]
   ]
  },
  "restore-live": {
   "screen": "Restore",
   "sha256": "4c5714ef4f5a63c760334097fd8090ee79d3b873d2ce7edd5316e1a6889ba415",
   "selectors": [
    "#rlOld",
    "#rlLook",
    "#restoreCats",
    "#rlRead"
   ],
   "pins": [
    [
     5.6,
     23.9
    ],
    [
     4.9,
     31.8
    ],
    [
     5.6,
     43
    ],
    [
     4.9,
     63.3
    ]
   ]
  },
  "vmware-host": {
   "screen": "Discovery → VMware and Hyper-V",
   "sha256": "c0afcff13505034f80eb319d5eae82a9f177415e5b9d4dd6f55c2062000a20c3",
   "selectors": [
    "#vmInvTree",
    "#vmObjTabs",
    "#vmDrawerBody",
    "#vmTargetSelect"
   ],
   "pins": [
    [
     21.8,
     57.7
    ],
    [
     40.9,
     53.3
    ],
    [
     40.1,
     57.6
    ],
    [
     87.5,
     11.5
    ]
   ]
  },
  "vmware-vm": {
   "screen": "Discovery → VMware and Hyper-V",
   "sha256": "3751830612d7328c2b7016e5464dc0c28987f6d60933f4d08d0523aa445f9ba4",
   "selectors": [
    "#vmDrawerTitle",
    "#vmObjTabs",
    "#vmMoveLinkButton"
   ],
   "pins": [
    [
     41.7,
     47.5
    ],
    [
     40.9,
     53.3
    ],
    [
     73,
     47.5
    ]
   ]
  },
  "vmware-utilization": {
   "screen": "Discovery → VMware and Hyper-V",
   "sha256": "9e6dfbbb6a97867ac3c3f1b249ca694bb796d100117a9b85fa2a247640d68766",
   "selectors": [
    "#hvuData [data-hvu-tile=\"cpu\"]",
    "#hvuHosts",
    "#hvuStatus"
   ],
   "pins": [
    [
     40.9,
     31.7
    ],
    [
     40.9,
     55.8
    ],
    [
     40.9,
     27.5
    ]
   ]
  },
  "hyperv-utilization": {
   "screen": "Discovery → VMware and Hyper-V",
   "sha256": "6e5c90d3f8fc108f75239e880d3e6bdb5764c5ff86f4318aef5dc72ea6948296",
   "selectors": [
    "#vmConnTabs [data-conn-server]:not([aria-selected=\"true\"])",
    "#hvuData [data-hvu-tile=\"cpu\"]",
    "#hvuHosts"
   ],
   "pins": [
    [
     27,
     16.1
    ],
    [
     40.9,
     59.2
    ],
    [
     40.9,
     83.4
    ]
   ]
  },
  "recorded-hosts": {
   "screen": "Discovery → Recorded hosts",
   "sha256": "6a7f7019fcbd9ca32665f40f4159ef4e9e26f25417d08c8d2812585c56e19756",
   "selectors": [
    "#haTiles [data-ha-filter=\"removed\"]",
    "#haSearch",
    "#haDetail"
   ],
   "pins": [
    [
     34.4,
     17.3
    ],
    [
     21.7,
     25.4
    ],
    [
     20.8,
     71.5
    ]
   ]
  },
  "vmware-readiness": {
   "screen": "Discovery → VMware and Hyper-V",
   "sha256": "2afd101758e59a2ceadb4e058fda11ad14436f24dafc071ca6324f85a6d834b8",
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
     18.5
    ],
    [
     57.9,
     28.2
    ],
    [
     86.6,
     28.2
    ],
    [
     40.9,
     43.8
    ],
    [
     79.5,
     59.8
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
   "sha256": "9d3a6c46f92a2854ccfdec2bebfda1712bc3782067b26f0adfdfc61ff91da8a0",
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
     16.5
    ],
    [
     21.7,
     27.1
    ],
    [
     21.7,
     36.3
    ],
    [
     21.7,
     72
    ],
    [
     21.8,
     90.8
    ],
    [
     87.4,
     92.8
    ]
   ]
  },
  "new-migration-how": {
   "screen": "Migration and replication → New migration",
   "sha256": "b66fadf07ed81ca9ba7dfb2644676e1574317bc755fe7320be9de6655664ceab",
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
     16.5
    ],
    [
     21.7,
     24.9
    ],
    [
     19.5,
     70.3
    ],
    [
     19.5,
     73.9
    ],
    [
     21.7,
     91.2
    ]
   ]
  },
  "new-migration-review": {
   "screen": "Migration and replication → New migration",
   "sha256": "9933c2a672d33497425eaeb814dd34324f781ea9e635f584f5d8c7430fc13bf0",
   "selectors": [
    "#nwStep h3, #nwStep h2",
    "#nwStep *@@Checks",
    "#pfNwPanel",
    "#nwConfirmTick"
   ],
   "pins": [
    [
     21.7,
     20.5
    ],
    [
     21.7,
     42.8
    ],
    [
     21.7,
     80.4
    ],
    [
     19.5,
     88.2
    ]
   ]
  },
  "new-migration-status": {
   "screen": "Migration and replication → New migration",
   "sha256": "ef596b1a623da8dfff087711d7b2902252de26bf4e99b6cf86aee051045fb8a8",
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
     16.5
    ],
    [
     21.7,
     26.2
    ],
    [
     30.6,
     33.4
    ],
    [
     21.8,
     37.9
    ],
    [
     75.2,
     21.1
    ],
    [
     33.5,
     66
    ]
   ]
  },
  "migration-plans": {
   "screen": "Migration and replication → Migration plans",
   "sha256": "48f581f170bcfaaf849b9999e4975f157e354316ecc191353eac75abf794d3ef",
   "selectors": [
    "#mpDetailSettings",
    "#mpSummary",
    "#mpRows .vm-track",
    "#mpRows .dp-read",
    "#mpPane",
    "#mpPane button@@Log"
   ],
   "pins": [
    [
     21.7,
     23.7
    ],
    [
     21.7,
     28.1
    ],
    [
     32.3,
     46.2
    ],
    [
     81.3,
     46.2
    ],
    [
     21.7,
     70.2
    ],
    [
     28.9,
     98.3
    ]
   ]
  },
  "migration-plans-waves": {
   "screen": "Migration and replication → Migration plans",
   "sha256": "f239dbb3adeb1ac0173aa3faf0d61034300b4ae4bc5e9d6dc542792cfbd26817",
   "selectors": [
    "#mpGoTitle",
    "#mpGoRows *@@I tested these",
    "#mpGoRows button",
    "#mpCutAt",
    "#mpConfirmTick"
   ],
   "pins": [
    [
     22.5,
     42.9
    ],
    [
     58.9,
     55.7
    ],
    [
     23,
     62.7
    ],
    [
     40.4,
     86.7
    ],
    [
     50.6,
     86.8
    ]
   ]
  },
  "plan-rolling": {
   "screen": "Migration and replication → Plan and runbook",
   "sha256": "007876c0d33042b39aa9020fe7dd2cb822c7f507afe2df7a85a58478ac874827",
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
     26.4
    ],
    [
     22.5,
     48.3
    ],
    [
     35.1,
     54.6
    ],
    [
     23.4,
     59.1
    ],
    [
     61.8,
     59.1
    ]
   ]
  },
  "hvbuild": {
   "screen": "Migration and replication → Build Hyper-V hosts",
   "sha256": "569bd0f2757e1351ce063d60a405d037272d01441253e8b214fa0268ed103a24",
   "selectors": [
    "#hbModeNew",
    "#hbModeCluster",
    "#hbUseVmware",
    "#hbBlank"
   ],
   "pins": [
    [
     21.7,
     27.8
    ],
    [
     41.5,
     27.8
    ],
    [
     19.5,
     33.8
    ],
    [
     87.4,
     92.8
    ]
   ]
  },
  "move-vms": {
   "screen": "Migration and replication → Move VMs",
   "sha256": "5059c8079f8f9d43c22b14b004a2543b9940a3ecc3d247bbb59f0f3f4d859889",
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
     31.1
    ],
    [
     40.9,
     41.1
    ],
    [
     81.3,
     47.4
    ],
    [
     40.9,
     62
    ],
    [
     40.9,
     68.1
    ]
   ]
  },
  "replicate": {
   "screen": "Migration and replication → Replicate servers",
   "sha256": "873cb3a812f33359282f5d70aa972fb86ec116a2e5cab008e94439bd843347c8",
   "selectors": [
    "#rpSummary",
    "#rpSetup",
    "#rpReceiverLink",
    "#rpAlertsTitle",
    "#rpRunbook",
    "#rpAgents .rp-progress-text@@Ready to cut over"
   ],
   "pins": [
    [
     21.7,
     17.3
    ],
    [
     22.5,
     30.2
    ],
    [
     56.9,
     27
    ],
    [
     65.8,
     24
    ],
    [
     21.7,
     68.5
    ],
    [
     44,
     81.7
    ]
   ]
  },
  "sql": {
   "screen": "Migration and replication → Move SQL databases",
   "sha256": "9cfadf6d2888f334aa3698908632618dddd90459921cf417dce288200ee9f9bd",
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
     22.5,
     16.7
    ],
    [
     30.9,
     28.9
    ],
    [
     28.9,
     41.1
    ],
    [
     55.2,
     49.6
    ],
    [
     22.5,
     52.3
    ],
    [
     83.8,
     45.1
    ]
   ]
  },
  "dc": {
   "screen": "Migration and replication → Move a domain controller",
   "sha256": "caee5faad3b46d520f3665ae09df4c4979d07ab71fda1a70e2d465f9091a7479",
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
     23,
     19.6
    ],
    [
     48.7,
     19.6
    ],
    [
     74.8,
     19.6
    ],
    [
     22.5,
     45.4
    ],
    [
     22.5,
     50
    ],
    [
     46.4,
     55.3
    ]
   ]
  },
  "shares": {
   "screen": "Migration and replication → Move file shares",
   "sha256": "d4b12b187d9483286c7ef12314edcb27fcd74299068db1f07057b52911c545ec",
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
     20.8
    ],
    [
     24.3,
     31.8
    ],
    [
     25.8,
     34.7
    ],
    [
     25.1,
     67.2
    ],
    [
     31.5,
     69.4
    ]
   ]
  },
  "convert": {
   "screen": "Migration and replication → Convert disk images",
   "sha256": "2dd2d0fed5c0d820d50fdf5eef31fbd24355baa65712c7af17623b26628c5355",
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
     18.7
    ],
    [
     21.7,
     24.3
    ],
    [
     21.7,
     33.3
    ],
    [
     19.7,
     53.3
    ],
    [
     39.2,
     59.5
    ],
    [
     35.2,
     64.2
    ]
   ]
  },
  "all-servers": {
   "screen": "Migration and replication → All jobs and servers",
   "sha256": "f2bdc3b36500eb8ac14ba64f3d422da7027e34e09a3b5b58e7c4b35ee7134a82",
   "selectors": [
    "#asSummary",
    "#asMethod",
    "#asActions",
    "#asRows *@@One step needs you",
    ".as-table [data-tsort-button]@@State",
    "#asPane"
   ],
   "pins": [
    [
     21.7,
     15.1
    ],
    [
     45.7,
     25.2
    ],
    [
     29.9,
     90.7
    ],
    [
     56.2,
     37.5
    ],
    [
     37.6,
     34.5
    ],
    [
     21.7,
     78.1
    ]
   ]
  },
  "rollback": {
   "screen": "Migration and replication → Roll back",
   "sha256": "864fbb25fe8e244e69f5e65ea01acecf6e5dcac022ca7f55d97126059144eea9",
   "selectors": [
    "#rbList *@@Can be rolled back",
    "#rbList button@@Roll back",
    "#rbMethod"
   ],
   "pins": [
    [
     29.7,
     24
    ],
    [
     37.5,
     24
    ],
    [
     29.5,
     30.7
    ]
   ]
  },
  "rollback-dialog": {
   "screen": "Roll back PRINT01",
   "sha256": "e9d585c8ced268af893d053358b780cac9cb066e2c8b2cca9f0c7b75f2fd9b2f",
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
   "sha256": "492a23f5ba983fe478ba0a7a2790cfc4ff0010cc03487e552bb540e7ea2e2136",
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
   "sha256": "9b30b9e3fc261450cdc41d2b33f8499aa3ace9ee710857869fa641a43a19b138",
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
     56.9
    ],
    [
     35.7,
     66.9
    ],
    [
     58.9,
     66.7
    ],
    [
     35.7,
     89.4
    ]
   ]
  },
  "about": {
   "screen": "Help → About and updates",
   "sha256": "5c8488def3ef32736fa5dc2a1c9ef674828322bee1988fbbaa99e5b321025d77",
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
     54.9
    ],
    [
     35.7,
     58.5
    ]
   ]
  }
 }
};
