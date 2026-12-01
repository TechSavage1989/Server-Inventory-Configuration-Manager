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
   "sha256": "04080c61110181fda5867e89eec64ab56fc11fd336efde667d7b64f0f6e81a84",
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
   "sha256": "67d6f2d11d5bb74dc8f9317795096b43985a8b6ec002d456dbcab579c3dee1b7",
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
   "sha256": "1d629f2d87f9c4c6af31e707c2dd6688fbf9fe9bb748101343475c336d5d03a2",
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
   "sha256": "3e5c645a5eeab9d0fa7d8cc30638a820676720bb9e046a46b7a9626788e33690",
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
   "sha256": "e2578069a6a47d8f92ede7210a81466136c370d4758f49b4211ec7bee34de162",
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
   "sha256": "95fa5d1d208bcb4c4c35f2b38a6ecc8730b3250ad125da016a5d42284466d3c8",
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
   "sha256": "3c2a4827c79dd62d94ebde9e18a98c5965d7da9363c76eda2483b9ffae78458f",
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
   "sha256": "1d432643ac7b44682deb965d839421b4e58a83b5cf782bd91d54ffc4d7aced14",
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
     32.3,
     46.2
    ],
    [
     81.4,
     46.2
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
   "sha256": "65a08f6ab18eb9a3d7fc3b33bf1d11c8a1a830c8b71083ba0c80891b245d538b",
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
     40.3
    ],
    [
     58.9,
     53
    ],
    [
     23,
     60.1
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
   "sha256": "29a3d4528e0e59af51bbfcf9ff8e7354732501de871bb442fd5df1ab0765330b",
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
   "sha256": "80754e107317b080e98ec81373692e0a8b2e13759c1092d9fc2f03dec6006c8d",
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
   "sha256": "3b07811ada475419e07625906e855372aa3ef281352b38e37a8311c5e0f8a1d1",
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
     34.6,
     84.7
    ]
   ]
  },
  "sql": {
   "screen": "Migration and replication → Move SQL databases",
   "sha256": "42874ef148936d5b006b932472371ae0a2c75c381ea1b62e971bbbe016a835bb",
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
   "sha256": "4ae9481351b02be87d6091035bf8a562e0a054e39febd927eef0af6b6d2ba57c",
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
   "sha256": "d6e0fe85ee48080ce69ad272344f3936b834e638d1f974027e6a471df45a86ca",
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
   "sha256": "952a4fd564807e8809c1b1183e717d48c7e7901112e40ec30a1233b78710fd11",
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
   "sha256": "7bfcca1e787e39636d4549a2f83fd4a33a028bfc9f2efe8106ea4d507c9118e3",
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
   "sha256": "86131e420e49740958d9cd0ca461fddc3452f0233d9174ede706a5d0775d66ba",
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
   "sha256": "339f5ad59f9d4ba807e1547b3115efda29cda7866650f01e4b9381c3bb1612dc",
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
