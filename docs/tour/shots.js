// Written by scripts/capture_tour.cjs: the screen each tour screenshot shows and where its pins sit (percent of the image).
window.TOUR_SHOTS = {
 "version": "3.4.13",
 "width": 1440,
 "height": 900,
 "shots": {
  "this-server": {
   "screen": "Discovery → This server",
   "sha256": "66df3b94bef5993f3015a33edbb5771d2da0981fd9cbb56721a76084c9072ee5",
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
   "sha256": "88d2db039e0c67bd8c98876453d8fa79b9873ae45fc9ce9b4752921d54a5034b",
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
   "sha256": "c2e46f1ac75256d34d728922f79734861fa1841e20c738f086649d5e1b15990d",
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
   "sha256": "3ff3196e99b6f23c9de516d025c346d2928f56b5ccd123579f7a23de3262b271",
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
   "sha256": "2eba3d8b06fa83fe2af4f42efb3f0b2328ebcfbc97fe7be92a72b8d5c77e631b",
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
   "sha256": "b57074dcdc149fb28e6b059c9543103495126d120e711279ace7010cb8159c27",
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
   "sha256": "2abbd7b44b8b08adf37950634391b7b624b22f61cb1a95986ef7eccb23f92ad3",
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
   "sha256": "0fa743bc57aba95ca22f120284aade1e678953de4934472b99ef3a92b8eebea8",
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
   "sha256": "7b8efe3c2d23e1d01213e8b173cd440dc40d8c9210cd20968bbdfbf54b293c97",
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
   "sha256": "542069eaff475b3da7d77ba1563be50b2c1e7e6e640dd021a7317ae2136a43f2",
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
   "sha256": "b3f64275f3e5f3c3d3b66a13dfd4d6c9dbac5d762374b0a12ecbc510480709a5",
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
   "sha256": "ceadca5c0f38a77038f2f1b283be7bbe36f06f6b9245fec0f99a9ebf404996bd",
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
   "sha256": "34c085a33aad3b47b5392d4ce124f7d64a6ee52fd40539cc9eac7e42609fbbce",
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
   "sha256": "c6d6d793d10220326756d04e31fd2a7f426ced0f62a95c2e4897457adc263819",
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
     33.3
    ],
    [
     21.7,
     38.6
    ],
    [
     46.1,
     57.9
    ],
    [
     78.7,
     59.2
    ],
    [
     47,
     94.9
    ],
    [
     52.9,
     83.3
    ]
   ]
  },
  "migration-plans-waves": {
   "screen": "Migration and replication → Migration plans",
   "sha256": "a1df6098f042dc32d6b768cdb903b93df78c6d68ebaa396b2c5d1c236669b95f",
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
     55.9
    ],
    [
     58.9,
     68.6
    ],
    [
     23,
     75.7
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
   "sha256": "166772b0de3b70fcd54b78803878f39f4777d3c4d083ea2da729f5de1e56ecee",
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
   "sha256": "7373b1f4f5a6cc3e56b1a2aac85ff7133fe33a305bf6abc705781e4ab3dae80f",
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
   "sha256": "22cb3b79b0716c0857dc57dbede83e9233958de59b0ddc43ac84bbad0b6420bd",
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
   "sha256": "d0267209de4ce2fee2881fbfbcf20cf581ae3fb89aafafce5e9ba71de9cf3023",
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
   "sha256": "656cb89dade52794358a3ede02661fb54fa8bc0689b2e7a20c9969ed5ed05cda",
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
   "sha256": "429a432b7d738b0cd4af84099a6e08f0b541a5e3fd334d3905f1ee873f3a0cf1",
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
   "sha256": "89098d3c8854ac43811860a8eec2711b31f7db007e7fcd3b414a070dfc635f2e",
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
   "sha256": "18f4469af2bc57819de313b7126733ef60dc4f3d6c8ed0160ae530da2918a26c",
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
   "sha256": "fc33e33985cbcf54b6a703a4c83dff7b29277219ee480bf9f571c7f5a05bc30e",
   "selectors": [
    "#asSummary",
    "#asMethod",
    "#asActions",
    "#asRows *@@One step needs you",
    ".as-table [data-tsort-button]@@State",
    "#asRows button@@Open plan"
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
     33.9,
     62.3
    ],
    [
     31.7,
     53.5
    ],
    [
     86,
     57
    ]
   ]
  },
  "rollback": {
   "screen": "Migration and replication → Roll back",
   "sha256": "5ac5bab3db814d8b62245fc5637e05342fa1138bdc81fa5b9e633d81944661a6",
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
   "sha256": "d78c9688c4a266dd856140f98a9755324d03ba4a7cd584e5c57cb7a26163c1b4",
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
   "sha256": "c401402efd1658aa756e3b3ae1f164a1cfa92745b9e7be95f01318a6e1ba5282",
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
   "sha256": "517e5fcf9f626fccf384a9d61b2221773f4c33c38d4e9f2cee781506b25ad893",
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
   "sha256": "98a1fd685a25af90c064810ef687be213363b259f97e596aa5636d6288de67dc",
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
