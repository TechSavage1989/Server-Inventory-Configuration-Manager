// Written by scripts/capture_tour.cjs: the screen each tour screenshot shows and where its pins sit (percent of the image).
window.TOUR_SHOTS = {
 "version": "3.4.14",
 "width": 1440,
 "height": 900,
 "shots": {
  "this-server": {
   "screen": "Discovery → This server",
   "sha256": "265fdbb893ed9317b1e5318f2f97c6acdc2503e26ade735510e90871d369bdc0",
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
   "sha256": "7ae5db0c58415662048a3b985e33006e67423945a284bc6a7064689a5832b348",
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
   "sha256": "cd80c6d7d580961a8965148db6f346370db7f47754645af957590d47dc0ed40c",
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
   "sha256": "28cd784854ba95a223b0f647607b0344225d8f60cdff144b254ffd1ffea9331f",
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
   "sha256": "ff6de71054087ca17eecf3deee115b71e915c7019a469e895dd21d68b09b751a",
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
   "sha256": "0f521f50426f9d727391d18f2530eac3f8728887f0c7afe8d42008a901636207",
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
   "sha256": "8f3423226d48dfcc7e36443a932c71a9d2f71b13c0f61a7f30ee9de5566a4943",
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
   "sha256": "952ec98ef2aaba38f1413eb240a9a4fa6a5df0ed0fe66e3fe87d8d5c9fcfdfd7",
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
   "sha256": "620bc9e8d72a3e13361ebc053505d38a62383514797d90d204cb8ccb092c85a2",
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
   "sha256": "86f4455aa12c6e6371875b33e6d809a2b4f234f0c12bb3b070998ea2a5e51dba",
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
   "sha256": "67d65730e72da646d9e6bfdde5e9611e811e578128be5f67947543abbc757b54",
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
   "sha256": "c0a42031ad7665695fdccb5d7eea8f019c7d4ff469bf07373b30fa1b896b9e0e",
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
   "sha256": "cb1b2e768f729b3e26e1f422a692b6e65e43893a1c49d5e7bc587ea6cdce7b30",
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
   "sha256": "b2cd3f75bab3ed527c7f5323c887d12d6c7d1857054174d124e7692d9b54c84b",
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
     32.3,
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
   "sha256": "e2ea1ac7822d85df9487a3191417d809ac707babff3f15236c55638e66e0fe14",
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
   "sha256": "4601063d1e3ecafe3fa475631bf078f3db9b87743eb4ac3c2fcb2e4a754db723",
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
   "sha256": "357d37be5e589b9a7fcef8378061b4fafdcc2f9fe97f5bc90ba5f771ebb475e1",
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
   "sha256": "329cbf430678208ccc052d315c2d37b78e09d0c42769c29b66ef4ffdf0f7b0a9",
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
   "sha256": "e73428fcbd80d66dd8cdc8599e5395570cecd6829daed3209afd53263e698b98",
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
   "sha256": "b1afa35b7ad650b72d375bdeb13706a2e88a2988c83bf7dfe60a70faa5adad96",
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
   "sha256": "fa58b95c6ef832e4623922c256cb10b5100cafad45c2748e3cc89b9e7a4a9253",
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
   "sha256": "045ef88539acd332bfee2ff18e0a1d53ce19019afd0001566f8a70e921d98a7f",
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
   "sha256": "346b424a18fa1ef3b56d06d4b49da6fb1c0c7f380420f502e0e2feecd5d82cc5",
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
   "sha256": "ec5e602a96c00699b731aebc715c1a810e6d6f35ff4147338cf83a8156fd8531",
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
   "sha256": "6d557bfaf3abf415af3c2eadc26d777612c756083c55ee0fb11adf0c5e564704",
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
   "sha256": "5cd27223baee1ad647340cba261caa2389ebd69996d2ba27565e95421c79d6b3",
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
   "sha256": "60e718de685acb6a1bd86aaeb72e3e2cd5c1d448444e0feabac533e01193a443",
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
   "sha256": "a2179fa3f6d65a495eaa2eb1e686752ea31a3797f5c9024cd7d6aa5d029791a4",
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
   "sha256": "8fa79986b0d389b2324fa50a324afed1be53d36c54f11324657552260d5ffa3e",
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
