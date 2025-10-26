#!/usr/bin/env node

import "source-map-support/register";
import * as cdk from "aws-cdk-lib";
import { HybridRWAStack } from "../lib/hybridrwa-stack";

const app = new cdk.App();

new HybridRWAStack(app, "HybridRWAStack", {
  description: "Hybrid Tokenized Asset Registry - Fabric + Cosmos",
  env: {
    account: process.env.CDK_DEFAULT_ACCOUNT,
    region: process.env.CDK_DEFAULT_REGION || "us-east-1",
  },
});

app.synth();
