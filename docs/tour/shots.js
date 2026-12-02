// Written by scripts/capture_tour.cjs: the screen each tour screenshot shows and where its pins sit (percent of the image).
window.TOUR_SHOTS = {
 "version": "3.5.0",
 "width": 1440,
 "height": 900,
 "shots": {
  "this-server": {
   "screen": "Discovery → This server",
   "sha256": "04e3785d27924dc2bcf96871c595eee73e34d12a9952c54f5f77734dfed57a13",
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
   "sha256": "d75a23dad2d30e452e2ce030f5fa2d96246315f1a99e36a3fca4a843c81dfdc9",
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
   "sha256": "a4c5978b7be50d3ed89e8ec80e23991cc521b532dbb7fb1cb2c5cb78a989ec1b",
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
   "sha256": "63635fb39164424bfb90533bfdc363afcae22d6cae4ccc4d6c2588b0e9e6292a",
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
   "sha256": "b990f661e7cbbbf39fc1790bef67d9cd71732ab93ae068469dd9933d884c3e17",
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
   "sha256": "a40355208008e6eeab23020e46ad63f54bf79e3f95d014a42287ba48e40954a3",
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
   "sha256": "b06cd9606f45f218d1ce00d67396c81c4ff8869a5b342c0974254abef65693d6",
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
   "sha256": "16635cc3159a5579afa918c2e6ae56ba0a5b8c985911388ec2f30e878ec7d050",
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
   "sha256": "5383e3dc5bc72c1b37116349019bd3f633041dd52a963e515e749a8627d93d7d",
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
   "sha256": "7a03188b291b48afe06c1339aeb04ad295af4c281df13cf693b344c2943796e1",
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
   "sha256": "ad59e9648f8c2b439222d11de2261e7bab8245fc44545d555fe3c498383ed6f7",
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
   "sha256": "92328ee99818c1c3f4d5522fd6c36a893ad13bdf69d3770f449ee525b53b0838",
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
   "sha256": "cd5cedcf2a0042bcc876e9d18bfde46da7feab319fa01cc6a12f0735702b2c9f",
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
   "sha256": "790e90e8e1f1e46b723902c77a636a015dc366b268449d88fb8f79b95836ac19",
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
     32.2,
     44.1
    ],
    [
     80.9,
     44.1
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
   "sha256": "c210c4c5248c82d68b0cc8718381fa3df3470ef659b894f9cfc4bd33fe669864",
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
   "sha256": "5d3ace91d53faf5e3a5b86883b0bade57982b5f8266bc2000006a03f26fae77a",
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
   "sha256": "10de8ebeff7b4000f43800be8402f6c3dc0368390ee2d0e186294d567cd3826e",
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
   "sha256": "f74c87d8a342edc37b96471482910df887aca4c200aa3314df2cce75238b5dae",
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
     31
    ],
    [
     40.9,
     41.1
    ],
    [
     81.3,
     47.3
    ],
    [
     40.9,
     61.9
    ],
    [
     40.9,
     68
    ]
   ]
  },
  "replicate": {
   "screen": "Migration and replication → Replicate servers",
   "sha256": "4d75668d59e5c971168145b219790f007266df00830764a9e1d0f973e9b8a9a8",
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
     17.3
    ],
    [
     21.7,
     23.7
    ],
    [
     40.2,
     30.6
    ],
    [
     72.8,
     17.3
    ],
    [
     21.7,
     72.1
    ],
    [
     43.8,
     85.3
    ]
   ]
  },
  "sql": {
   "screen": "Migration and replication → Move SQL databases",
   "sha256": "eb30f53447d5eb58206577330920d07241b87ef9f88d4d0311a5ad52bba30cb0",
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
   "sha256": "7f760b3b6f42e9ab79d6e17af52fe62143b7f6650aeebb7f9d32d0da9b35c586",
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
   "sha256": "3977d6d63cd7e1e5f8580ce09fff08cd948b595dd13c1b0f47b495cc0a4a1a57",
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
   "sha256": "7973cbea7351cadfbe70d7dceac90795a53983df8bb142ba4d6dc22d2e989440",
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
   "sha256": "2198f2a39508b94cfeb92761a8ab0afab00d4316c2ee89fe900270ceed1096b4",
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
   "sha256": "10f0ed102aa0cb014713b4beac36126ade3b305fa3f1a047319b5636dba0c9f3",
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
     37.4,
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
   "sha256": "1e77f029f18404b73bc11f631b6d5f0df96b3eba74487e82fa52a77e8ee41e77",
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
   "sha256": "a3ae300acfdb882f558458542b89286552c98459d0436b7281ac4eb1941c06fb",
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
   "sha256": "3ba1af76b800c2c315c101cb85b4cf294ad662d3aeb655afdeb0c753a97197c0",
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
   "sha256": "59fcec2e3b8d60dc6095612b36cfcdd0b615db97fd132bf12737d2a523a4f368",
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
