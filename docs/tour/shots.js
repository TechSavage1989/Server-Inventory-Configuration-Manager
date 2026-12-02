// Written by scripts/capture_tour.cjs: the screen each tour screenshot shows and where its pins sit (percent of the image).
window.TOUR_SHOTS = {
 "version": "3.5.1",
 "width": 1440,
 "height": 900,
 "shots": {
  "this-server": {
   "screen": "Discovery → This server",
   "sha256": "5b2f6535dbf022d88a7bbbba0f6ddde54b54a1c4cd6b8c0deb301d8646718242",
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
     23.7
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
   "sha256": "cc9836fb0cf02919e46f00cfb0cd47a4edbfcc7953c7de0bc2c4ad02075f14ca",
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
   "sha256": "1c9e30604261d9d737fd13626009a4253a86ca864e24ae568e25c8c6987338b0",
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
   "sha256": "9b0ec8aee5b91d167954629bda1a47a1bb4a3e6437dd76ed6f0b96f7a8e6b33b",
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
   "sha256": "dca2628b30217efd9ef4bd09c6eb7b15a5eb453536bdc2d1c97aeb91ad9865b6",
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
   "sha256": "bf23b4e8226d2940a5e601f03aac9b5dd5977736a27f9e7e012d258619c4ea14",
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
   "sha256": "38b70de85eb6409ca16ce17d0ec88ae5db5105fd885bd936769c838eb8bd19e6",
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
   "sha256": "419bd27e5bf015b35d0c19406623021d7eb118daccf63dc62c3610bb9027a6f4",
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
   "sha256": "ba0c214ba2daa1444f8614035c7675141ffd59454f0edf6b94cfddb2c528a187",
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
   "sha256": "2e6304ec93dec0b210fb7e9834fb12069dd7131d8be64db0f80d5a535923818b",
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
   "sha256": "c9e5f11336eac860165db5b6f0d34665f675eb71dd143a5ad843391bf2bf32f2",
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
     76.2
    ],
    [
     19.5,
     79.8
    ],
    [
     21.7,
     97.1
    ]
   ]
  },
  "new-migration-review": {
   "screen": "Migration and replication → New migration",
   "sha256": "ce49ff3777668c26eb5f79539f7f50e34d3961fd706206e9318504c3e3a22a00",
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
   "sha256": "62c6be57b0a45f10dfa18199e84941897f7d9ee2f876e8e4da019fb7195fa7cb",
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
   "sha256": "26a3b67b64da7ffd8decd78c7101799425c9339ea0ac1e85c2bcdf7d8643f9e2",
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
     77.7,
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
   "sha256": "25db13a8ceb52b120c48b1ac2e5e6e2688020bfd7be32ff373c355539caebf5a",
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
   "sha256": "6c7de8e77826c177e3cfdb9d356231e9dbb3466163199cb34b8ff9650c4aae19",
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
   "sha256": "ded311452d4b9e1c3fa9b1a8b22fb6245517facfe1ff5e5d25db0d6ccedbe6c4",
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
   "sha256": "864ad5005561e4cfd84bdf03554f258ef2297ed808e5a497ab8458674465523d",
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
   "sha256": "2d9c516564e8349b3370a374fc13db1c84bf970cf2bfcdaf2795a31564ec18dc",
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
   "sha256": "27a940e0b12f2995edd7198da7e552bfa50d5066d9167b58ca96b199a2ffeacd",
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
   "sha256": "4cfd52a3846408d2eabfebf3cf0f74ace1432d1496908ec927bdd9f4a354a1eb",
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
   "sha256": "445be4a92ee1b97237717e6e13d4ba0c4eb53e21bc8be1bc44eac21a9a9cb3dc",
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
   "sha256": "c5cd0b39b4ef69b8e4d1170c62d97ed5fca708f1dc5a5a1588e438ec862328e4",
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
   "sha256": "c0b2fd95b4f82fc578920108d375bb0f0416e74711122f9166eeaceee3451f28",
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
   "sha256": "1034886c19317a19481457c49a579c32bbc85756b4a4b67452d93941b3bda7bc",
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
   "sha256": "ac01bd313fb31487b3a43d99eebb3ccd93cada5724f182b270509f6be6e3e64d",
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
   "sha256": "16274e21f1d243da124d4a1dff1c98d23ab111995067aeb4fee170d1a67f3a10",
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
   "sha256": "6f3be20ed5e93c53e9ab28a46d54ec30b840ccc1ba671d86e6612956b3e3b16f",
   "selectors": [
    "#cfmStyleSelect",
    "#pgReservePct",
    "#pgStopPct",
    "#pgMaxCopies",
    "#pgBizMbps"
   ],
   "pins": [
    [
     52.5,
     16.2
    ],
    [
     35.7,
     57
    ],
    [
     35.7,
     67
    ],
    [
     58.9,
     66.8
    ],
    [
     35.7,
     89.5
    ]
   ]
  },
  "about": {
   "screen": "Help → About and updates",
   "sha256": "26c1719b77e7718405652c4b85859385900333af51af32a1ef80acb430f14f1f",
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
