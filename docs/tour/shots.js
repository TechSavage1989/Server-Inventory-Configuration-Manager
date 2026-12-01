// Written by scripts/capture_tour.cjs: the screen each tour screenshot shows and where its pins sit (percent of the image).
window.TOUR_SHOTS = {
 "version": "3.4.16",
 "width": 1440,
 "height": 900,
 "shots": {
  "this-server": {
   "screen": "Discovery → This server",
   "sha256": "e51c08e6cdd4676e524b1d1ce443b7f956aecf06c3909f5d12e9674814568856",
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
   "sha256": "da1a7784ce3e57b1a1c95287120003037e9645deb160411028aec3ff0ac9c5ff",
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
   "sha256": "c29f0ae4330ea06ee504ae3f376251feca1200721d4ed869396dfa24a55b5890",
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
   "sha256": "70f0d603e53c1d0959102a4c9c292f0e6024e879a3a1c66bc59f129edd59f200",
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
   "sha256": "cd6bea9481e5ebf429ead47f4327b1fd07d4e02f33e30c844b19837e89a9de73",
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
   "sha256": "f7fe46c5fec3c45f29b022ec8f92225b027c4dfb77ead13bb8321f74a8d6f216",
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
   "sha256": "49111718623f0a8f65186f2b76af68c3db08d3fb9b7949056138bf60aa0432ca",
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
   "sha256": "746108d0c2c5c3371cc5a2af3d055ea1640c3f0e648e701c3981d3ff20e53fde",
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
   "sha256": "4d46f5ed482a69574ffcd335dc8967051b61509e607913b2b7aa71d52eee3f46",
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
   "sha256": "bc91eba41f8613b23f5be0beb1e07b27b99619fc5d52bde59064f75a925bff6c",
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
     21
    ],
    [
     21.7,
     31.5
    ],
    [
     21.7,
     40.7
    ],
    [
     21.7,
     76.4
    ],
    [
     21.8,
     95.3
    ],
    [
     87.4,
     92.8
    ]
   ]
  },
  "new-migration-how": {
   "screen": "Migration and replication → New migration",
   "sha256": "cc84c7c0fa1b3bcbedde643138ab49f2257c37ca918ab7b3cf44fffbf5de12a8",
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
     29.3
    ],
    [
     19.5,
     74.8
    ],
    [
     19.5,
     78.3
    ],
    [
     21.7,
     95.7
    ]
   ]
  },
  "new-migration-review": {
   "screen": "Migration and replication → New migration",
   "sha256": "8b796ad222187353eee9356fcb7256d26fe762aa7f9177cefdfd088a1c36b7aa",
   "selectors": [
    "#nwStep h3, #nwStep h2",
    "#nwStep *@@Checks",
    "#pfNwPanel",
    "#nwConfirmTick"
   ],
   "pins": [
    [
     21.7,
     25
    ],
    [
     21.7,
     47.3
    ],
    [
     21.7,
     84.9
    ],
    [
     19.5,
     92.7
    ]
   ]
  },
  "new-migration-status": {
   "screen": "Migration and replication → New migration",
   "sha256": "ac6ba3c81136950a9b78515271dc358ded62445a73eb8fdc83775ece516ab182",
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
     30.6
    ],
    [
     30.6,
     37.9
    ],
    [
     21.8,
     42.3
    ],
    [
     75.2,
     25.5
    ],
    [
     33.5,
     70.5
    ]
   ]
  },
  "migration-plans": {
   "screen": "Migration and replication → Migration plans",
   "sha256": "3f9a86724d2fc43cb2e1fe33202ea62cd031cecc68c7eaf86834b2bd47b8880b",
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
     81.4,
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
   "sha256": "af16dc80039c2ff1ab4993064325993dad96981d5fd0ed71ed21a185e6119cf0",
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
     41.1
    ],
    [
     58.9,
     53.8
    ],
    [
     23,
     60.9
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
   "sha256": "f02b81d2ef9b53bda3eb5868eef1410b10a6670feb566a1828476b6f88e39b5f",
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
   "sha256": "d41a8124a7d40b6775ab3bfd7c884e931a7fac225e2abc29bc9812272fd44d37",
   "selectors": [
    "#hbModeNew",
    "#hbModeCluster",
    "#hbUseVmware",
    "#hbBlank"
   ],
   "pins": [
    [
     21.7,
     32.3
    ],
    [
     41.5,
     32.3
    ],
    [
     19.5,
     38.2
    ],
    [
     87.4,
     92.8
    ]
   ]
  },
  "move-vms": {
   "screen": "Migration and replication → Move VMs",
   "sha256": "c075c132138932077a12d51c272b09affd11e3ce5678a6e93c0b6825f46f4a03",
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
   "sha256": "e57ae7902d1bbfcf8a5cf5240801e9f7745d22141c7264ba113058feed270622",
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
   "sha256": "1b978a4f0adbb0e2bb2ad31f12f41aca078162c0055d17b0584031c2b8689f71",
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
   "sha256": "622ddeb39bae5b06497ba3df8c0059cf697787a432ddef9433854cc1a98e47d2",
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
   "sha256": "63baa1e49ddb07bf8bb84dc5df27cfcaccc922fcfc2a9a64c0a39f70610b80cf",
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
   "sha256": "77e804bc6008ee9ef7fe0ba020cb821ded8cdae50aa13e10f2e174dd0fc6bf88",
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
   "sha256": "6636e9a317800ce25428c61002c591f199b05480c64f34aa07a9abdb54330e14",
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
   "sha256": "f4591a23447cd95f2030e0573f53e6f1e8c256299087e784e65d6f8ecc5fb9a2",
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
   "sha256": "bf304e955c7fbaf42f10d54f5a94ee075757124f65f766a86748d0b43ee4a91e",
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
   "sha256": "7673d922dbd8854081ad0533dc4216240c21587e40e4f27084d46e2be901c94f",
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
   "sha256": "dd5f78f150764f39d565eb12e0722b4b8170b381d9ae4ed036cc3421ba1e8607",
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
   "sha256": "8a4fe93fd7b396f5650189d600d22e9212f8aab2ab02c183594f1c95f36f914f",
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
