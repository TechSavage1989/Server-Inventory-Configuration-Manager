// Written by scripts/capture_tour.cjs: the screen each tour screenshot shows and where its pins sit (percent of the image).
window.TOUR_SHOTS = {
 "version": "3.4.10",
 "width": 1440,
 "height": 900,
 "shots": {
  "this-server": {
   "screen": "Discovery → This server",
   "sha256": "6dbf0e8ed84d73a38b7421d2e80c9b5d46f2838c4bceafe23963dea5db1392af",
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
   "sha256": "f258c50d1b2b7248d5a00caaac223223b173d411fe52bc6e8d5bd01cf2578d4b",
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
   "sha256": "7bf4e4a2a56e2e12a123af68032e3f196e4ff3b792030cbc81329efe12c6d99a",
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
   "sha256": "cafae626fa4380c38402584eb3cf4588b6f30d6f051511b3ff42dba7b4d731e8",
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
   "sha256": "b956f62128697b288cdd1b0eba4007414a8696f439d577ae01925b148af59f60",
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
   "sha256": "969d2b56e8c4a803cbd4de5a3eb97f60b28647b4d8e05ac07dbac6e89f1c7dd6",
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
   "sha256": "86be9eed77b243f1ac7283a2ce5109bf639f6db8edd3ddf520c939d75ce36041",
   "selectors": [
    "#vmConnTabs [data-conn-server]:not([aria-selected=\"true\"])",
    "#hvuData [data-hvu-tile=\"cpu\"]",
    "#hvuHosts"
   ],
   "pins": [
    [
     21.7,
     25.1
    ],
    [
     40.9,
     71.1
    ],
    [
     40.9,
     95.3
    ]
   ]
  },
  "vmware-readiness": {
   "screen": "Discovery → VMware and Hyper-V",
   "sha256": "4670a2516c2dbdd062eb5604d6594eaba26f7a6220e2cad45fae12d54ced6c14",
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
   "sha256": "83ba14f86f2a0e99f308aed38badeff0feee908db4c93d5e2faeaa0e54ec7afe",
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
   "sha256": "93fab241f72b13544d6596b8811e5fcede12db4ace9d4125a600080aafe1392b",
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
   "sha256": "89b24387ac07a54cba9edb65a77ba76c861c572fa1ce0619a6331c8c610894bf",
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
   "sha256": "9d80f130d396e5eb887856a8e77444fdeaefc3823249b46d0ab3531751659e0d",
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
   "sha256": "5f6146cc6c2de489d23e22de81398b701057e2b3270d4f52f8a7c944898f9936",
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
     68.1
    ],
    [
     51.7,
     77.1
    ]
   ]
  },
  "migration-plans-waves": {
   "screen": "Migration and replication → Migration plans",
   "sha256": "e289551a222a3f724cb4fd187ca9d50dce95a8e6fa7494add8020f630e6febd7",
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
     63.1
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
     86.8
    ]
   ]
  },
  "plan-rolling": {
   "screen": "Migration and replication → Plan and runbook",
   "sha256": "089e6a94a59eb964d1462e8e2f756b1455b92501202aae2c7cc1c9ed6956db2a",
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
   "sha256": "ed144a42271ec6a5c66f70d7a51449ac14486bcdc324068947fb958dbda0ba63",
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
   "sha256": "d7de66fbc3ccec72971bb45a44fcfabd29eb06b8c1cd3deb1bc6cf372c17cb39",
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
   "sha256": "4593e6c686560b831392993acc3a8d3c2ee639d515bf6105c9ebcfdfde83f876",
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
     22.4,
     36.1
    ],
    [
     54.7,
     32.9
    ],
    [
     65.7,
     29.9
    ],
    [
     21.7,
     72
    ],
    [
     34.8,
     88
    ]
   ]
  },
  "sql": {
   "screen": "Migration and replication → Move SQL databases",
   "sha256": "aac063ed7c83f2d6d4d7a742c1e8feed30aa78f22b5f50cbdefcfdced0d77517",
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
   "sha256": "a7e2d900044cd365e37f043ae6a4a0ac83cd6e8d427795078a53d7fdaaa4d6ce",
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
   "sha256": "f780acc5d5cec05ea0004be9971cb00d67aa76280bdb6fdea22307cd29eae1c3",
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
   "sha256": "1885b70694ba34205c37ecff5042c5f1a0c96a822dc4d763c02ce34be365223c",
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
   "sha256": "fc5918db06bf55c1e9f3cb7244153ae39c1dc0fbcdd8d57361ac4407256945da",
   "selectors": [
    "#asSummary",
    "#asMethod",
    "#asActions",
    "#asRows *@@Seeded and kept in sync",
    ".as-table [data-tsort-button]@@State",
    "#asRows button@@Open plan"
   ],
   "pins": [
    [
     21.7,
     26.3
    ],
    [
     54.9,
     31.3
    ],
    [
     21.7,
     34.9
    ],
    [
     34.4,
     63.7
    ],
    [
     32.9,
     41.2
    ],
    [
     85.2,
     44.5
    ]
   ]
  },
  "rollback": {
   "screen": "Migration and replication → Roll back",
   "sha256": "a5e1930873ba824827e172c1e204acee7c0d15e5c3a346ab7aee8279d83f23e0",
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
   "sha256": "da3da137882e0d9470a9e9cac3c2c0fdd2ac0671e400cb07beb52e68f45ddbfd",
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
   "sha256": "c6fa8437e960bf9e1aa70c6bc9f4149b0b69fa66c117fa55f839b519232a23a8",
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
   "sha256": "3da4c79d8efcd62bc0fa33a5bf8a1c7d3fb93120063677131b8df9a0bd2acacc",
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
   "sha256": "9cfdbb75b27dc3175f5702e39a9bcd984ec5e9f1e117b393410efeb54116abfc",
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
  },
  "recorded-hosts": {
   "screen": "Discovery → Recorded hosts",
   "sha256": "a070e658f8f1a68f26845398b52626b42e3f38e556ae85d1bbf737211690571c",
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
     45.9
    ]
   ]
  }
 }
};
