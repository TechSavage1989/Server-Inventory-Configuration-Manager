// Written by scripts/capture_tour.cjs: the screen each tour screenshot shows and where its pins sit (percent of the image).
window.TOUR_SHOTS = {
 "version": "3.3.13",
 "width": 1440,
 "height": 900,
 "shots": {
  "this-server": {
   "screen": "Discovery → This server",
   "sha256": "64795509aba594a3b8e04f0440d2bb0523b833197d06f2ae1e0a89206013ff72",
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
   "sha256": "843f74cb234cc28c5c6f9e41759a67febec6d1760d87674c4fcf6b815727595e",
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
   "sha256": "fa4cca29341c69e73d075d5ffa0a93e391a1eb7d430a6650df2f589666c1ba42",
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
   "sha256": "9aeeb0758d66d6e24e0e09b1dd8d23cc35bd1bb1d77065bf5fc5ad60e88aca41",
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
   "sha256": "316787bc97fcb48ab191bb8b12c55f09225b299f1aa2a1fecbdaa5abc9036250",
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
   "sha256": "4b1a416d949a6a607fced2e1bd28b0e5b29a2c35f085648696e1befac150acd9",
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
   "sha256": "5774284282c537003c652c50202fe67334fb033fe8f5b45cb21c8faedc4daf62",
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
   "sha256": "9eabf8406ec49b06df517306b1444680fb702bd2cfa70083b8508fcb86cc0001",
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
   "sha256": "f885ff5cc580cef49640ffc9c48ef99a5a30433768957f7785903b5c377b9796",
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
   "sha256": "b4e0c36f2b6e737b20bf81440048cd73843d12f5dcc38fe69680a05d46262c55",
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
   "sha256": "8c661c7a8af983ff76a8106545a6dc0fff52196c8b76ddd2f61a69c581ca60d7",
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
   "sha256": "ca5c13603078db0933e4ba975b0a08d821dcf9b0149092e388d652bc4c2a9b4c",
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
   "sha256": "549e73bcf5838879e8daaab8f580e75096de5fc7649c119d54b9007925f03fec",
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
   "sha256": "e5530c703118e0d673306ceee4495bc3e22d83c8fb878d33b71988793f7f62b4",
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
   "sha256": "83e80f15cfcb2e5fade75cae30ca94fba05c0ff7e328c2cebb05af8381d03042",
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
   "sha256": "4361b9b260bf57920195a7489e39eb095764437817269753666d4eec3e039208",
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
   "sha256": "cc7076797d062f21c59e46d7bbcbbbb59ff10fea926822744f73324959ffb0dd",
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
   "sha256": "ffa015e6d45a015a765ee0c767e5ce61352c0a7d704f261727dac8083dbce887",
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
   "sha256": "ccf5a93a1c879a7cc156303942fc8a79c8f856c0810f8ccaf87a76633a65894a",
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
   "sha256": "6c072bdeedc8de3b1b3882b4d58d5f0a39f90c55da657bc2165a17885a00fa32",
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
   "sha256": "bdd3fbbfe4910a587d54c5d18d47ddc5f365b3f2a18a1a726579271022e03d2a",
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
   "sha256": "7218466e9d5abf4c53daf6181859473c6a797189c4a3e7e46fb0ac77c99e8f0e",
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
   "sha256": "4389b630de9451c26d6f6262194f6931c261d65681c493bd7cd705007af0ae69",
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
   "sha256": "e3a17eb34f18d4091b8facfa9ffa312171432b79b566d13d45321396bace7c68",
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
   "sha256": "3264fc0a8f8beeaf457855115e30292b266552f371fc5623fc12efdb5f4b283f",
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
   "sha256": "0b8e8e8e1862eeb642f651a759a0e68f1ff70b63475fc7278262858b08fd64a2",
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
   "sha256": "5c6f3e72afc31f0005e09f9f7bfe7444c43bda86a98dcc4eb0cac7ef00982781",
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
   "sha256": "309899934235b9e70755b4f157935e9772758e66cd3310a6f25f0612f625fac1",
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
