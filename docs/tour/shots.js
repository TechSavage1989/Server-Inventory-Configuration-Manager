// Written by scripts/capture_tour.cjs: the screen each tour screenshot shows and where its pins sit (percent of the image).
window.TOUR_SHOTS = {
 "version": "3.4.15",
 "width": 1440,
 "height": 900,
 "shots": {
  "this-server": {
   "screen": "Discovery → This server",
   "sha256": "e9cd20cedfef73c97e7a6c76c649d6e44f6a58b75bf97e786af72cb85057dccb",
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
   "sha256": "7f7a5f1bfae97d83bf0a36b14431d656e18577f62ffd8b8963de242491006614",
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
   "sha256": "7866f05d635c900c510a6f60b6aaaca96a4539df4e02ac89f67a6c7c5e8f22df",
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
   "sha256": "12f3893bbf65bbbf811dd603f4cbfb2ef718398044e7d5c457aef19eb2cbf4d5",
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
   "sha256": "41b19d2e287aeb05942bb4bbed66a90ac238a4ddc9fa44cc11aa9908524d3c40",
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
   "sha256": "7dea46c3a98295e3bf1182d70341825590378c391c9513cb31bcfd2c2feba4bb",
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
   "sha256": "4a9daba4cf14e4f8f70a3c8a654e78e01d62349f6f16348e22354608991c2c50",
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
   "sha256": "41f8cd149a7e6e62b511c6bd60997f7a79c144113cdc25a98013195cd1a53031",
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
     21.7,
     32
    ]
   ]
  },
  "vmware-readiness": {
   "screen": "Discovery → VMware and Hyper-V",
   "sha256": "11943f6b676a5b7dda86ea777b441d765055eb56164e1b1ba399faefe5bdf0b7",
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
   "sha256": "128cb45c6e8e9dcf2ecd2a422d9b06579904797cab84aa9664cf227d774119d1",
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
   "sha256": "11ef36f090135d98579de9d9f72fd420423c4cb02b3a2a163cbb4796b51a3dde",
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
   "sha256": "3837cf6b17007255d02a5f6d50954b5ff19d2eae887bcacb4ea75f404ce5f91b",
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
   "sha256": "e5016ea4d06c4ef55f76f2f4a8b30739e3f9dd643798bd2d2821cbfd9157fae4",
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
   "sha256": "56f5170a19042b93fedcad2a51096efc741a25ef039b5f83f109ea3e5185adc0",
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
     24.3
    ],
    [
     21.7,
     31.9
    ],
    [
     32.3,
     44.1
    ],
    [
     81.4,
     44.1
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
   "sha256": "2c610e9d4e2a1836a4f47472ca95557a0ab55c7835e072ad838e5e029f5309e6",
   "selectors": [
    "#mpGoTitle",
    "#mpGoPills [data-mp-gopill]",
    "#mpCutAt",
    "#mpConfirmTick"
   ],
   "pins": [
    [
     74.9,
     37
    ],
    [
     81.7,
     37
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
   "sha256": "92b7ff8067171feb321ab0a3185bb6f71eeb705694c4b8acd42ae35f5534c19d",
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
   "sha256": "52b0d52815783c86dbe5bdcc51b3edf0c09e13e7232a1842bf1ca96377ad4686",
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
   "sha256": "ba1b2bd4a1bb677424e61424fb5c2ca6faa5f416504db1cc0c5a22788b4a5a27",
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
   "sha256": "3ea0e2605972beb6f5ecb5c487aab9f935efd7326617384ffb756f22c2fc9e7b",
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
     34.7,
     84.7
    ]
   ]
  },
  "sql": {
   "screen": "Migration and replication → Move SQL databases",
   "sha256": "7c3d3691185d83813dd093bcabea978735b1d0882a93e437c426cefc66588aba",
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
     30.9,
     28.9
    ],
    [
     28.9,
     41.1
    ],
    [
     55.2,
     49.6
    ],
    [
     22.5,
     52.3
    ],
    [
     83.8,
     45.1
    ]
   ]
  },
  "dc": {
   "screen": "Migration and replication → Move a domain controller",
   "sha256": "2fc5987fe886b219f0fd44f87f3cc451b957ba60182d9487ec2a78c5c71e797d",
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
   "sha256": "1a07d9a8572c12c28491f6b5aa50c96db96af5552823a76ccf91f5b7688ece25",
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
   "sha256": "69cf3933bf00a05f857d375f07877e35f462cfaf1b2e2251ba0fdcfd91700cfe",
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
   "sha256": "07a1c3e3cda0878b13b6a1bbdc0c54de1c4655d2407d331d1aa1864ee8d3c987",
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
     76.4
    ]
   ]
  },
  "rollback": {
   "screen": "Migration and replication → Roll back",
   "sha256": "679b6f0a1b77d7443c43aca27a040e70e8182ec5ca5d0c5a89575ab1107469c5",
   "selectors": [
    "#rbList *@@Can be rolled back",
    "#rbList button@@Roll back",
    "#rbMethod"
   ],
   "pins": [
    [
     26.1,
     25.6
    ],
    [
     22.4,
     33.6
    ],
    [
     29.5,
     41.4
    ]
   ]
  },
  "rollback-dialog": {
   "screen": "Roll back PRINT01",
   "sha256": "ff33dbec7fe42dbe913f6c873e5e7ff27c026d025736e169a3c68dd4890143c1",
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
   "sha256": "fedf74e5cb258c2e19f6ddea34bf67454964ebfbecac977e1aaa8e0fe7159500",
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
   "sha256": "69673c6e9db4956e3a682fd96d3143593f27e400bb64355620555ec0850c27cd",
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
   "sha256": "de080fca153ae061c0b5b66323291ed1120dc053240d36b665492cd6a17cc34a",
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
