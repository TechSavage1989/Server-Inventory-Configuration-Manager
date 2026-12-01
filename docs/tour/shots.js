// Written by scripts/capture_tour.cjs: the screen each tour screenshot shows and where its pins sit (percent of the image).
window.TOUR_SHOTS = {
 "version": "3.4.13",
 "width": 1440,
 "height": 900,
 "shots": {
  "this-server": {
   "screen": "Discovery → This server",
   "sha256": "f8679b930e04b5de4dcab7fbc73e857d875d7c6ea6ca328f5837a634c15b50cd",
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
   "sha256": "628428aaf27720735b3920200f104b9646bacc29abdd1591d548c2574b44ebbe",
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
   "sha256": "99b6e6d0a06d4b5785cd72e2d1646f15f56330dfd23abd954d077bafda20e98b",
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
     34.3
    ],
    [
     5.6,
     45.5
    ],
    [
     4.9,
     65.8
    ]
   ]
  },
  "vmware-host": {
   "screen": "Discovery → VMware and Hyper-V",
   "sha256": "9af56598339ed9a6d861d350b32cf001450b6f93da0e3d9a6e59aa9e7e32cc79",
   "selectors": [
    "#vmInvTree",
    "#vmObjTabs",
    "#vmDrawerBody",
    "#vmTargetSelect"
   ],
   "pins": [
    [
     21.8,
     70.7
    ],
    [
     40.9,
     66.2
    ],
    [
     40.1,
     70.5
    ],
    [
     87.5,
     21.5
    ]
   ]
  },
  "vmware-vm": {
   "screen": "Discovery → VMware and Hyper-V",
   "sha256": "1beda08c74ab87cee0d6ff87915a099fe85986f3b5766a043450bd04200dd93c",
   "selectors": [
    "#vmDrawerTitle",
    "#vmObjTabs",
    "#vmMoveLinkButton"
   ],
   "pins": [
    [
     41.7,
     60.4
    ],
    [
     40.9,
     66.2
    ],
    [
     73,
     60.4
    ]
   ]
  },
  "vmware-utilization": {
   "screen": "Discovery → VMware and Hyper-V",
   "sha256": "39a31ca5ca41ce7677494af3f4a5c7c1e0235aa4136b9e6ea41724fc02a1e7c3",
   "selectors": [
    "#hvuData [data-hvu-tile=\"cpu\"]",
    "#hvuHosts",
    "#hvuStatus"
   ],
   "pins": [
    [
     40.9,
     40.8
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
   "sha256": "0ae0a8c1a1cf17f810696c58958126372ec53e09e545bac678395b7b8f517c07",
   "selectors": [
    "#vmConnTabs [data-conn-server]:not([aria-selected=\"true\"])",
    "#hvuData [data-hvu-tile=\"cpu\"]",
    "#hvuHosts"
   ],
   "pins": [
    [
     27,
     25.3
    ],
    [
     40.9,
     68.4
    ],
    [
     40.9,
     92.5
    ]
   ]
  },
  "recorded-hosts": {
   "screen": "Discovery → Recorded hosts",
   "sha256": "629e120967eb90427b8e46328476113628e93920598c168444b5b84dbff4ff6d",
   "selectors": [
    "#haTiles [data-ha-filter=\"removed\"]",
    "#haSearch",
    "#haDetail"
   ],
   "pins": [
    [
     34.4,
     23.5
    ],
    [
     21.7,
     31.6
    ],
    [
     21.7,
     38.1
    ]
   ]
  },
  "vmware-readiness": {
   "screen": "Discovery → VMware and Hyper-V",
   "sha256": "bc80ac2cdd498b9513d186a35cd9960d153f94e3b516cea08501243552d6b1db",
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
     37.3
    ],
    [
     86.6,
     37.3
    ],
    [
     40.9,
     52.9
    ],
    [
     79.5,
     69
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
   "sha256": "4cc0fe997bf720c9db0d4a7c4e11f9f3759646d748836b0d8a78862e4f88585c",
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
   "sha256": "8a4464b943942168d86263070e65758bc84ac4b61decb46d18a0246eea3e7e94",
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
     74.9
    ],
    [
     19.5,
     78.5
    ],
    [
     21.7,
     95.9
    ]
   ]
  },
  "new-migration-review": {
   "screen": "Migration and replication → New migration",
   "sha256": "272ab79851e69600e3d3ab5f11c098161d0516bbb7a2a13706ca19b8468f6147",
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
     47.4
    ],
    [
     21.7,
     85.1
    ],
    [
     19.5,
     92.8
    ]
   ]
  },
  "new-migration-status": {
   "screen": "Migration and replication → New migration",
   "sha256": "567c4d2b0689b40151a3a0f8275155b7fd3bf7571f3985e4f12870dfbd75c797",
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
     33.5,
     66.4
    ]
   ]
  },
  "migration-plans": {
   "screen": "Migration and replication → Migration plans",
   "sha256": "e77cadbf955fd25e7d1fd78ed81533ce7fa67cbb64f939109c179cc6467459b9",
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
     33.3
    ],
    [
     21.7,
     38.6
    ],
    [
     32.2,
     56.7
    ],
    [
     81.2,
     56.7
    ],
    [
     21.7,
     68.4
    ],
    [
     28.9,
     96.6
    ]
   ]
  },
  "migration-plans-waves": {
   "screen": "Migration and replication → Migration plans",
   "sha256": "f54907344ab126b8bdd791f46c15009a7865d81e2618c6c3b1e43eaed23dd4e7",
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
     40.2
    ],
    [
     58.9,
     52.9
    ],
    [
     23,
     60
    ],
    [
     40.4,
     86.6
    ],
    [
     50.6,
     86.7
    ]
   ]
  },
  "plan-rolling": {
   "screen": "Migration and replication → Plan and runbook",
   "sha256": "699f500d8848b0c2ab9791b1056ebc47f0775e7787eea71d0482c7fb3f499c3e",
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
     34
    ],
    [
     22.5,
     55.8
    ],
    [
     35.1,
     62.1
    ],
    [
     23.4,
     66.7
    ],
    [
     61.8,
     66.7
    ]
   ]
  },
  "hvbuild": {
   "screen": "Migration and replication → Build Hyper-V hosts",
   "sha256": "bb378316c776b42ca8f9d2f4d75b354074ccc1034bcef1934d1a7f86fcfd97c8",
   "selectors": [
    "#hbModeNew",
    "#hbModeCluster",
    "#hbUseVmware",
    "#hbBlank"
   ],
   "pins": [
    [
     21.7,
     31.8
    ],
    [
     41.5,
     31.8
    ],
    [
     19.5,
     37.8
    ],
    [
     87.4,
     92.8
    ]
   ]
  },
  "move-vms": {
   "screen": "Migration and replication → Move VMs",
   "sha256": "ec6222322f091ff426f5e4cd55dbc6a28ad2bbe33d82cb67ad3216cdf00aea8c",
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
     54.9
    ],
    [
     40.9,
     69.4
    ],
    [
     40.9,
     75.6
    ]
   ]
  },
  "replicate": {
   "screen": "Migration and replication → Replicate servers",
   "sha256": "a51b5a1de950a0695d5f35772726542594fe0703800d818a98500b6e708b5393",
   "selectors": [
    "#rpSummary",
    "#rpSetup",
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
     22.5,
     36.4
    ],
    [
     56.9,
     33.2
    ],
    [
     65.8,
     30.2
    ],
    [
     21.7,
     74.6
    ],
    [
     34.6,
     90.9
    ]
   ]
  },
  "sql": {
   "screen": "Migration and replication → Move SQL databases",
   "sha256": "8f3f74f1145e401c7d3449107a06430da942be84882d80a27c7860f731138d06",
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
     22.9
    ],
    [
     30.9,
     35
    ],
    [
     28.9,
     47.3
    ],
    [
     55.2,
     55.8
    ],
    [
     22.5,
     58.4
    ],
    [
     83.8,
     51.2
    ]
   ]
  },
  "dc": {
   "screen": "Migration and replication → Move a domain controller",
   "sha256": "55725c5c828095d7f0d37d32a2132975a382fd871d5d57cb1d8908d030d5939b",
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
     25.8
    ],
    [
     48.7,
     25.8
    ],
    [
     74.8,
     25.8
    ],
    [
     22.5,
     51.6
    ],
    [
     22.5,
     56.1
    ],
    [
     46.4,
     61.5
    ]
   ]
  },
  "shares": {
   "screen": "Migration and replication → Move file shares",
   "sha256": "2bbb45b9e828b8b95b2c7d38813aa46e64d730924353cd395c06952111bcaf2e",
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
     25.2
    ],
    [
     24.3,
     36.3
    ],
    [
     25.8,
     39.2
    ],
    [
     25.1,
     71.7
    ],
    [
     31.5,
     73.9
    ]
   ]
  },
  "convert": {
   "screen": "Migration and replication → Convert disk images",
   "sha256": "e9f7b90cd196180dbecfe51618bb9833c12801309bdd715be6b65bdcf880b5bf",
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
     57.8
    ],
    [
     39.2,
     63.9
    ],
    [
     35.2,
     68.7
    ]
   ]
  },
  "all-servers": {
   "screen": "Migration and replication → All jobs and servers",
   "sha256": "4f828059ba306984147f9d6151b7a173e1d6e7d78ecf2975e480456cc88ee929",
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
     28.9
    ],
    [
     45.7,
     44.1
    ],
    [
     29.9,
     90.7
    ],
    [
     56.2,
     56.5
    ],
    [
     37.6,
     53.5
    ],
    [
     21.7,
     76.4
    ]
   ]
  },
  "rollback": {
   "screen": "Migration and replication → Roll back",
   "sha256": "efad858f268d3a076b52a0d26183a669cfe5742003c79479a310c82b7e311387",
   "selectors": [
    "#rbList *@@Can be rolled back",
    "#rbList button@@Roll back",
    "#rbMethod"
   ],
   "pins": [
    [
     26.1,
     30
    ],
    [
     22.4,
     38.1
    ],
    [
     29.5,
     45.8
    ]
   ]
  },
  "rollback-dialog": {
   "screen": "Roll back PRINT01",
   "sha256": "76af49b36947d2a5903ef038595f9962f08475229934297cc400a7c95341b24e",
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
   "sha256": "9f8c9fa4d690301e64cab07036bccc137d8559ba32d2021c5f9914699e3a2de4",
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
   "sha256": "f0df5531e9d01b26909fddb229b4322a0eb3a994d4dfe0f6e027080cc0b27ef1",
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
   "sha256": "b648866799fd9eb3a4f088c33775f452db0eab6af047302c009fec5bee7881ad",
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
