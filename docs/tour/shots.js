// Written by scripts/capture_tour.cjs: the screen each tour screenshot shows and where its pins sit (percent of the image).
window.TOUR_SHOTS = {
 "version": "3.3.12",
 "width": 1440,
 "height": 900,
 "shots": {
  "this-server": {
   "screen": "Discovery → This server",
   "sha256": "bfc22af41bded831c6eec2d8c6d7f00e70caa3c1a7150f1b8ac5cc9d2037ecc1",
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
   "sha256": "247fb716174f137342039d2369a34306c55adf9c94788d54d28fc1653df5c083",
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
   "sha256": "187483c71c7eaf3eec83d2e7cbc0bc34e2ad19efa0f20f252cce0ec1ed5b0394",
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
   "sha256": "0e334ed94b16dbce20a418b4709b432dfb01c74b1991dca3a1b79a96b8782e56",
   "selectors": [
    "#vmInvTree",
    "#vmObjTabs",
    "#vmDrawerBody",
    "#vmTargetSelect"
   ],
   "pins": [
    [
     21.8,
     68.3
    ],
    [
     40.9,
     63.8
    ],
    [
     40.1,
     68.1
    ],
    [
     87.5,
     21.5
    ]
   ]
  },
  "vmware-vm": {
   "screen": "Discovery → VMware and Hyper-V",
   "sha256": "693fce31bcc31a89b576dac783afb9a5cda58fb7fbe2227835ca1b4b8029a95a",
   "selectors": [
    "#vmDrawerTitle",
    "#vmObjTabs",
    "#vmMoveLinkButton"
   ],
   "pins": [
    [
     41.7,
     58
    ],
    [
     40.9,
     63.8
    ],
    [
     73,
     58
    ]
   ]
  },
  "vmware-utilization": {
   "screen": "Discovery → VMware and Hyper-V",
   "sha256": "fa5877c40dfe1f9e15b8366301aa298313ddfb122edc488b746689af3115ace3",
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
  },
  "hyperv-utilization": {
   "screen": "Discovery → VMware and Hyper-V",
   "sha256": "d704fca710c0ec78fc8e183f5c45964a23c485f17ee41ab16c4c25f78bfdaf3b",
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
  "vmware-readiness": {
   "screen": "Discovery → VMware and Hyper-V",
   "sha256": "490d357bc801b556be9893ced2ed3e4035c2097c49974fd4f795f5fc53207dc2",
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
   "sha256": "aba267a1e7aee30e127db50efce5bf114934d4d8ad1a9d5ad578a23fb32f14a8",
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
   "sha256": "6582902eb61fdd37080654d401c0a30e6e1f3e6674c610e6c8b85e169cff4333",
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
   "sha256": "b09a357d4518faf51dccc90c1402132d91e1df76ff62a0d57a608428eaf0ed5e",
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
   "sha256": "60507d390fdc471038a30554dbcdbc0c7ce7bfb62b049e0a37d91d96ca608a1c",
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
   "sha256": "041461bd948c3728e383085824a13926f2838a3ffad138757d399db826962878",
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
     75,
     55.7
    ],
    [
     46.2,
     66.4
    ],
    [
     51.7,
     75.4
    ]
   ]
  },
  "migration-plans-waves": {
   "screen": "Migration and replication → Migration plans",
   "sha256": "9221a4c8225a8fe0ee20dbe92300c435a70dd3a7c32363e2e8a8e01f9c650db2",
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
     50.3
    ],
    [
     58.8,
     63
    ],
    [
     22.9,
     70.1
    ],
    [
     22.4,
     86.7
    ],
    [
     32.6,
     86.7
    ]
   ]
  },
  "plan-rolling": {
   "screen": "Migration and replication → Plan and runbook",
   "sha256": "90dbe8bdf012fd7dd6a21b1ca0e5ddd03996f8fa9512956de405919ce3689d56",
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
   "sha256": "6b98f8f0f3d8d2e4785fd2861523cbaefb46bd18a6ff9c681f7ad3b1c4652ff3",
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
     54.8
    ],
    [
     22.4,
     76.4
    ]
   ]
  },
  "move-vms": {
   "screen": "Migration and replication → Move VMs",
   "sha256": "8e179c85d94850c215346bd712e79651bbdfefe2d35593626d5ea664848554a1",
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
   "sha256": "561047f51e8df040c18341638c965fcfcfd743943b958133dee5a58ae81e14d3",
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
   "sha256": "a1796064fc468a4214b91c3200594bd01e859db496e9f8f137b4d1ab6f256ba1",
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
     29.9,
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
   "sha256": "998b0ec356ba6fa1b15e8c74d5f16c9f98c0cdb11e80c80497bdc9c71215bb74",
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
   "sha256": "837d79ccadf7c6c91cf7ef129cbc5cb115081754f14353917ac7445c00f70523",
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
   "sha256": "4e88aaad6bf131b6972a585c6e2cda59fa0c40e92e0f0a4d4169c82980ceec5a",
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
   "sha256": "78e4c31cdef468723ae1af8cdc5a27c2f47d9744e0b486f719823b9be80fbf8f",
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
   "sha256": "fc927b47580a5da5ac194cfa48d44f5d0a39b2ad6b1ae27d0fc136d7363e4dc2",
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
   "sha256": "5c2a682f05a054eacab08aec348ed7b314b8595f6aa0f655ff5fdc37644cb8fc",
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
   "sha256": "b479b2ef75ee8304032a7e04e4ed4c2e842f4ca590ae398646e7285ee21adf9f",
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
   "sha256": "ae2aadb6b42342d7a502813f3e672804c9f3b97f0b863b3005068233304a8876",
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
   "sha256": "bdffb662947d9e74ec79def44aa48d90ab81fa59ca5fd461ce6c27c97fe85569",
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
