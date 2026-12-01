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
   "sha256": "a0e10a6e96b891476f64000dfe2b74d488d3a21b966cc142aa88689b3a39770a",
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
   "sha256": "843da94f5e6aedfa7193a0067d366e44636f434b6ece88079f19e653ed11d7cc",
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
   "sha256": "547a9eba3562b62f5cf93851070e8dd6c8a716d64a20690046d5be8b7f3f40a4",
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
   "sha256": "f2d8541722a3bac630f2b422e66a8298d106b76b9e4dc9abbaec3b20dce331ec",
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
   "sha256": "933714caac99776a4343f060ff8470ae04caee1f89374f041bff5753d45d8447",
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
   "sha256": "9bed2d3d26f5bd93b10b0877df21290ec1ae2d60e4bd0d2fb27004736db76a3d",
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
   "sha256": "a11cc006fa9c7608af9dc9929d996cadf72e88fe6c2240e159064b87392c1504",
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
   "sha256": "798b3504c0a1fadb3079154e816884f1d2109a4b745ca9ab00c5ee4dde29556a",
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
   "sha256": "3f950f33b95aa530636305485a7469d18941b58d28bb98d2a713a1538fc5b900",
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
   "sha256": "c59de79f2761440f8f8c33ac2d6fdfe5550264474dbdb12f55e80fe2bf1d8ea9",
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
   "sha256": "39e69cffa93fa5430de1261d524112c91183a298eff1dd2e4aa8d65a63caf2ee",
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
     32.2,
     46.2
    ],
    [
     81.4,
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
   "sha256": "8ce27b02d14af5a3810383d00eef1cd380763456c56c1281d6bc9821cf312c8d",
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
   "sha256": "31adda836f750e7a70f997f7144becf556e53ed3d61e47ed41670a595f9620e4",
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
   "sha256": "f88cf0edb7bd552ca8b9ee39cc214830d4e92fd26903fffb75e41cbd86034e7a",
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
   "sha256": "e9e68dafdf3b3c6af58238baef5bf97e485202469ab7365f38a9ab138051e18e",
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
   "sha256": "557d97ada3d459d4a7f23448bb77080d4021bd896cfc7b612326adb1366e3b19",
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
     30.4,
     28.8
    ],
    [
     28.9,
     39.1
    ],
    [
     55.2,
     47.6
    ],
    [
     22.5,
     50.3
    ],
    [
     83.8,
     43.1
    ]
   ]
  },
  "dc": {
   "screen": "Migration and replication → Move a domain controller",
   "sha256": "2f9322062c4bdf51f3f994fc807af26fdeedff3bdddf0acd81af83e33000e307",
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
   "sha256": "b95aeb9513d752447a5b7495c24e9daac8574ad47fff9cc09d760e3d99af3d1f",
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
   "sha256": "92b59719d7ab37c96c53a2699997f09b6fefcaa8a960af7a75fb9a8bfecc1a51",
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
   "sha256": "059d5c0b762fe8d061472bbcd67defe2918d0cb107b9d67dc51de8fe1106d1fa",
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
   "sha256": "19b5041f5fc33b038570901c27ffb4e0bf9846e85e6776e985e42dfb04467856",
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
   "sha256": "92ed09700476ff9b3169f8bb8ea7180a569d18d8ff3c930399039d1720145779",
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
   "sha256": "0e16b9a2172f4ccfaadc89a5da092bf330e6677b5588ba3895ddcb2c15e68581",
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
