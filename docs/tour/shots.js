// Written by scripts/capture_tour.cjs: the screen each tour screenshot shows and where its pins sit (percent of the image).
window.TOUR_SHOTS = {
 "version": "3.5.0",
 "width": 1440,
 "height": 900,
 "shots": {
  "this-server": {
   "screen": "Discovery → This server",
   "sha256": "15e11871c9cde2907c83cb3dd70972e086787374b77f5eacddbc51bb20f2abfa",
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
     16.6
    ],
    [
     39.5,
     21.2
    ],
    [
     39.5,
     34.4
    ],
    [
     45.2,
     42.3
    ],
    [
     40.3,
     53.6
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
   "sha256": "020021366714ef4935108601a6962793b01ddcef83f2923db6461b12f1cab07e",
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
     31.2
    ],
    [
     4.9,
     53.8
    ],
    [
     4.9,
     58.2
    ],
    [
     5.6,
     72.3
    ],
    [
     87.5,
     93.4
    ]
   ]
  },
  "restore-live": {
   "screen": "Restore",
   "sha256": "9208f3a9008825b1dd4749cf360f1d6384d8122ee43f73c018663427b556d6e6",
   "selectors": [
    "#rlOld",
    "#rlLook",
    "#restoreCats",
    "#rlRead"
   ],
   "pins": [
    [
     5.6,
     26.3
    ],
    [
     4.9,
     34.1
    ],
    [
     5.6,
     45.3
    ],
    [
     4.9,
     65.7
    ]
   ]
  },
  "vmware-host": {
   "screen": "Discovery → VMware and Hyper-V",
   "sha256": "dbc2a54c917010c89be0cd7e1631e781f980fda8f0f8d14b327acd492218b5ab",
   "selectors": [
    "#vmInvTree",
    "#vmObjTabs",
    "#vmDrawerBody",
    "#vmTargetSelect"
   ],
   "pins": [
    [
     21.8,
     60.1
    ],
    [
     40.9,
     55.6
    ],
    [
     40.1,
     59.9
    ],
    [
     87.5,
     13.8
    ]
   ]
  },
  "vmware-vm": {
   "screen": "Discovery → VMware and Hyper-V",
   "sha256": "0c94558633b10e7864cbadd7a0ff246e1a8ebff8a291ae8a5cde16b402bf954d",
   "selectors": [
    "#vmDrawerTitle",
    "#vmObjTabs",
    "#vmMoveLinkButton"
   ],
   "pins": [
    [
     41.7,
     49.8
    ],
    [
     40.9,
     55.6
    ],
    [
     73,
     49.8
    ]
   ]
  },
  "vmware-utilization": {
   "screen": "Discovery → VMware and Hyper-V",
   "sha256": "7adabdfcd4507a1c943d27cf9f2e5b8e551dc59758f3bccb2da1a80b60b6cbe2",
   "selectors": [
    "#hvuData [data-hvu-tile=\"cpu\"]",
    "#hvuHosts",
    "#hvuStatus"
   ],
   "pins": [
    [
     40.9,
     34
    ],
    [
     40.9,
     58.2
    ],
    [
     40.9,
     29.9
    ]
   ]
  },
  "hyperv-utilization": {
   "screen": "Discovery → VMware and Hyper-V",
   "sha256": "454cf2cfefb7474115ce196e58340c8301dc1fe4d7ac541aa1b9d299458fc473",
   "selectors": [
    "#vmConnTabs [data-conn-server]:not([aria-selected=\"true\"])",
    "#hvuData [data-hvu-tile=\"cpu\"]",
    "#hvuHosts"
   ],
   "pins": [
    [
     27,
     18.4
    ],
    [
     40.9,
     61.6
    ],
    [
     40.9,
     85.7
    ]
   ]
  },
  "recorded-hosts": {
   "screen": "Discovery → Recorded hosts",
   "sha256": "b348f0e84942a21bf237e60b862bda3be8f02b0461bd098ee32ec29731a6bdac",
   "selectors": [
    "#haTiles [data-ha-filter=\"removed\"]",
    "#haSearch",
    "#haDetail"
   ],
   "pins": [
    [
     34.4,
     19.7
    ],
    [
     21.7,
     27.7
    ],
    [
     20.8,
     63.9
    ]
   ]
  },
  "vmware-readiness": {
   "screen": "Discovery → VMware and Hyper-V",
   "sha256": "23effb8ea9792d358a42ca0f37e7b9e9dac6940c1c274f26192fecabdc8a5414",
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
     20.9
    ],
    [
     57.9,
     30.5
    ],
    [
     86.6,
     30.5
    ],
    [
     40.9,
     46.1
    ],
    [
     79.5,
     62.1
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
   "sha256": "a17c899dc1a8a1de0e0ebf17f55d91c5e21f66007f09e05d3e28a64f7d56719b",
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
     18.8
    ],
    [
     21.7,
     29.4
    ],
    [
     21.7,
     38.6
    ],
    [
     21.7,
     74.3
    ],
    [
     21.8,
     93.2
    ],
    [
     87.4,
     92.8
    ]
   ]
  },
  "new-migration-how": {
   "screen": "Migration and replication → New migration",
   "sha256": "b2f8e02387b065bd77df00c7dd28146b9b37959319f7919ba7fea70b5d1e0c32",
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
     18.8
    ],
    [
     21.7,
     27.2
    ],
    [
     19.5,
     72.7
    ],
    [
     19.5,
     76.3
    ],
    [
     21.7,
     93.7
    ]
   ]
  },
  "new-migration-review": {
   "screen": "Migration and replication → New migration",
   "sha256": "888252f5c16942e3dcf155b2e99da5fda5b7f3c176082833be1d8adae0e5a660",
   "selectors": [
    "#nwStep h3, #nwStep h2",
    "#nwStep *@@Checks",
    "#pfNwPanel",
    "#nwConfirmTick"
   ],
   "pins": [
    [
     21.7,
     22.8
    ],
    [
     21.7,
     45.2
    ],
    [
     21.7,
     82.8
    ],
    [
     19.5,
     90.6
    ]
   ]
  },
  "new-migration-status": {
   "screen": "Migration and replication → New migration",
   "sha256": "5e6b2d7565d4ab00d4f637aa5e08538153db05716d21cd83f64e68515468b013",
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
     18.8
    ],
    [
     21.7,
     28.5
    ],
    [
     30.6,
     35.7
    ],
    [
     21.8,
     40.2
    ],
    [
     75.2,
     23.4
    ],
    [
     33.5,
     68.4
    ]
   ]
  },
  "migration-plans": {
   "screen": "Migration and replication → Migration plans",
   "sha256": "57009d69028342c9ec9c84f0e44ad55b245cc156b593cd5828ece45d68af7934",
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
     26.6
    ],
    [
     21.7,
     34.2
    ],
    [
     32.6,
     46.4
    ],
    [
     77.4,
     46.4
    ],
    [
     21.7,
     70.2
    ],
    [
     30.5,
     98.3
    ]
   ]
  },
  "migration-plans-waves": {
   "screen": "Migration and replication → Migration plans",
   "sha256": "ebc9ea935aadc06486e74f23f8c0c50d39637eb1fd8134afbef926938a01c648",
   "selectors": [
    "#mpGoTitle",
    "#mpGoPills [data-mp-gopill]",
    "#mpCutAt",
    "#mpConfirmTick"
   ],
   "pins": [
    [
     74.9,
     39.3
    ],
    [
     81.7,
     39.3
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
   "sha256": "25c09efd7bd7dff7e13818779f2529ec9633e8d3dd91b31f1551764e9ab01703",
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
     28.8
    ],
    [
     22.5,
     50.6
    ],
    [
     35.1,
     56.9
    ],
    [
     23.4,
     61.5
    ],
    [
     61.8,
     61.5
    ]
   ]
  },
  "hvbuild": {
   "screen": "Migration and replication → Build Hyper-V hosts",
   "sha256": "7403a2872d9ffad9d04e80303f57aa3ccbf65c2ce6aaebd48f8b8b82840316b1",
   "selectors": [
    "#hbModeNew",
    "#hbModeCluster",
    "#hbUseVmware",
    "#hbBlank"
   ],
   "pins": [
    [
     21.7,
     30.1
    ],
    [
     41.5,
     30.1
    ],
    [
     19.5,
     36.1
    ],
    [
     87.4,
     92.8
    ]
   ]
  },
  "move-vms": {
   "screen": "Migration and replication → Move VMs",
   "sha256": "2fe76cc4cf820a0a85a6f708637913eb42c5a87dc2b58280827fb00a27c2302a",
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
     33.3
    ],
    [
     40.9,
     43.4
    ],
    [
     81.3,
     49.7
    ],
    [
     40.9,
     64.3
    ],
    [
     40.9,
     70.4
    ]
   ]
  },
  "replicate": {
   "screen": "Migration and replication → Replicate servers",
   "sha256": "3bc3ad75202b9e815b2d37c0dbd172e1b9465f34bcefcb9c77a281fd5366f749",
   "selectors": [
    "#rpSummary",
    "#rpSetupFold",
    "#rpReceiverLink",
    "#rpSummary [data-rp-filter=\"alerts\"]",
    "#rpRunbook",
    "#rpAgents .rp-progress-text@@Ready to cut over"
   ],
   "pins": [
    [
     21.7,
     19.7
    ],
    [
     21.7,
     26
    ],
    [
     40.2,
     33
    ],
    [
     72.8,
     19.7
    ],
    [
     21.7,
     74.4
    ],
    [
     43.3,
     87.7
    ]
   ]
  },
  "sql": {
   "screen": "Migration and replication → Move SQL databases",
   "sha256": "3809cd9dee962e7ce84bef720441bc0cca8f591e425df63049790cca5cf5d60a",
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
     19.1
    ],
    [
     30.4,
     31.1
    ],
    [
     28.9,
     41.4
    ],
    [
     55.2,
     49.9
    ],
    [
     22.5,
     52.6
    ],
    [
     83.8,
     45.4
    ]
   ]
  },
  "dc": {
   "screen": "Migration and replication → Move a domain controller",
   "sha256": "9995c7d49097b26e49dd6ebba8fab8d711842ccbd420b89beef2b210726f43f0",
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
     22
    ],
    [
     48.7,
     22
    ],
    [
     74.8,
     22
    ],
    [
     22.5,
     47.8
    ],
    [
     22.5,
     52.3
    ],
    [
     46.4,
     57.7
    ]
   ]
  },
  "shares": {
   "screen": "Migration and replication → Move file shares",
   "sha256": "8c9e57fc1cc3d619da2d0c8f8ac5e4e39dad3c72277f1a11ed4e1ce6f259924e",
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
     23.1
    ],
    [
     24.3,
     34.1
    ],
    [
     25.8,
     37.1
    ],
    [
     25.1,
     69.6
    ],
    [
     31.5,
     71.7
    ]
   ]
  },
  "convert": {
   "screen": "Migration and replication → Convert disk images",
   "sha256": "7a091e43cf0dfaef85e0efd30bb31e449a2d1bd5797d482f16397c2eff1d57c9",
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
     21.1
    ],
    [
     21.7,
     26.7
    ],
    [
     21.7,
     35.6
    ],
    [
     19.7,
     55.6
    ],
    [
     39.2,
     61.8
    ],
    [
     35.2,
     66.5
    ]
   ]
  },
  "all-servers": {
   "screen": "Migration and replication → All jobs and servers",
   "sha256": "adba311c194baacd985ece23ae7d76b465691b420098fe0180a907052bcdeab2",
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
     17.5
    ],
    [
     44.7,
     27.5
    ],
    [
     21.7,
     90.7
    ],
    [
     53.3,
     39.9
    ],
    [
     34.6,
     36.9
    ],
    [
     21.7,
     75.6
    ]
   ]
  },
  "rollback": {
   "screen": "Migration and replication → Roll back",
   "sha256": "9dfcd629f3dc9edf35f34d0751c358f7ccd9014e50fbd1039bbd9b6de29b55b3",
   "selectors": [
    "#rbList *@@Can be rolled back",
    "#rbList button@@Roll back",
    "#rbMethod"
   ],
   "pins": [
    [
     29.3,
     26.4
    ],
    [
     37.3,
     26.4
    ],
    [
     29.5,
     33
    ]
   ]
  },
  "rollback-dialog": {
   "screen": "Roll back PRINT01",
   "sha256": "e3b0a99c86e8b6bbec8e12e67b6ef66ca4b2bb0e92e41e8ce627a6db657c2742",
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
   "sha256": "3ced0ca94e2ff22364292def792904efaeaa9f9e5d7773cc40add7dbdefafbe2",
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
   "sha256": "770b72371e67d42421cd7e01d38ed417e0ccb77cb43f1b5f92e5ec146c16c0bc",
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
     97
    ]
   ]
  },
  "about": {
   "screen": "Help → About and updates",
   "sha256": "933787b03ae96e55cbe854e01ffe4493847a69647962888e8f67213d9ccb23cc",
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
