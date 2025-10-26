import * as cdk from "aws-cdk-lib";
import * as ec2 from "aws-cdk-lib/aws-ec2";
import * as ecs from "aws-cdk-lib/aws-ecs";
import * as ecsPatterns from "aws-cdk-lib/aws-ecs-patterns";
import * as elbv2 from "aws-cdk-lib/aws-elasticloadbalancingv2";
import * as iam from "aws-cdk-lib/aws-iam";
import * as logs from "aws-cdk-lib/aws-logs";
import * as managedblockchain from "aws-cdk-lib/aws-managedblockchain";
import * as secretsmanager from "aws-cdk-lib/aws-secretsmanager";
import * as ssm from "aws-cdk-lib/aws-ssm";
import { Construct } from "constructs";

export interface HybridRWAStackProps extends cdk.StackProps {
  fabricNetworkName?: string;
  cosmosRpcEndpoint?: string;
  ibcRelayerEndpoint?: string;
}

export class HybridRWAStack extends cdk.Stack {
  public readonly fabricNetwork: managedblockchain.CfnNetwork;
  public readonly fabricMember: managedblockchain.CfnMember;
  public readonly bridgeService: ecsPatterns.ApplicationLoadBalancedFargateService;
  public readonly frontendService: ecsPatterns.ApplicationLoadBalancedFargateService;

  constructor(scope: Construct, id: string, props?: HybridRWAStackProps) {
    super(scope, id, props);

    // ============================================
    // AWS Managed Blockchain for Hyperledger Fabric
    // ============================================

    const fabricNetworkName =
      props?.fabricNetworkName || "hybrid-fabric-network";

    // Create Fabric network
    this.fabricNetwork = new managedblockchain.CfnNetwork(
      this,
      "FabricNetwork",
      {
        networkConfiguration: {
          name: fabricNetworkName,
          framework: "HYPERLEDGER_FABRIC",
          frameworkVersion: "2.4",
          votingPolicy: {
            approvalThresholdPolicy: {
              thresholdPercentage: 50,
              proposalDurationInHours: 24,
              thresholdComparator: "GREATER_THAN",
            },
          },
          networkFrameworkConfiguration: {
            networkFabricConfiguration: {
              edition: "STARTER",
            },
          },
        },
      }
    );

    // Create Fabric member
    this.fabricMember = new managedblockchain.CfnMember(this, "FabricMember", {
      networkId: this.fabricNetwork.ref,
      memberConfiguration: {
        name: "hybrid-member",
        description: "Member for Hybrid Tokenized Asset Registry",
        frameworkConfiguration: {
          networkFabricConfiguration: {
            edition: "STARTER",
            adminUsername: "admin",
            adminPassword: "change-me",
          },
        },
      },
    });

    // ============================================
    // VPC and Networking
    // ============================================

    const vpc = new ec2.Vpc(this, "HybridRWA-VPC", {
      maxAzs: 2,
      natGateways: 1,
      subnetConfiguration: [
        {
          cidrMask: 24,
          name: "public",
          subnetType: ec2.SubnetType.PUBLIC,
        },
        {
          cidrMask: 24,
          name: "private",
          subnetType: ec2.SubnetType.PRIVATE_WITH_EGRESS,
        },
      ],
    });

    // Security Group for Bridge Service
    const bridgeSecurityGroup = new ec2.SecurityGroup(
      this,
      "BridgeSecurityGroup",
      {
        vpc,
        description: "Security group for Bridge service",
        allowAllOutbound: true,
      }
    );

    bridgeSecurityGroup.addIngressRule(
      ec2.Peer.anyIpv4(),
      ec2.Port.tcp(50051),
      "Allow gRPC traffic"
    );

    // ============================================
    // Cosmos IBC Configuration
    // ============================================

    const cosmosEndpoint =
      props?.cosmosRpcEndpoint || "https://cosmos-rpc.example.com:26657";

    // Store Cosmos endpoint in SSM
    new ssm.StringParameter(this, "CosmosEndpoint", {
      parameterName: "/hybridrwa/cosmos/endpoint",
      stringValue: cosmosEndpoint,
      description: "Cosmos SDK RPC endpoint for IBC",
    });

    // IBC Relayer endpoint
    const ibcEndpoint =
      props?.ibcRelayerEndpoint || "https://ibc-relayer.example.com";

    new ssm.StringParameter(this, "IbcEndpoint", {
      parameterName: "/hybridrwa/cosmos/ibc-endpoint",
      stringValue: ibcEndpoint,
      description: "IBC Relayer endpoint",
    });

    // ============================================
    // ECS Cluster for Services
    // ============================================

    const cluster = new ecs.Cluster(this, "HybridRWACluster", {
      vpc,
      clusterName: "hybridrwa-cluster",
      containerInsights: true,
    });

    // Log group for services
    const logGroup = new logs.LogGroup(this, "HybridRWALogGroup", {
      logGroupName: "/hybridrwa/ecs",
      retention: logs.RetentionDays.ONE_WEEK,
      removalPolicy: cdk.RemovalPolicy.DESTROY,
    });

    // ============================================
    // Bridge Service (Fargate)
    // ============================================

    // IAM role for Bridge service
    const bridgeTaskRole = new iam.Role(this, "BridgeTaskRole", {
      assumedBy: new iam.ServicePrincipal("ecs-tasks.amazonaws.com"),
      inlinePolicies: {
        ManagedBlockchainAccess: new iam.PolicyDocument({
          statements: [
            new iam.PolicyStatement({
              effect: iam.Effect.ALLOW,
              actions: [
                "managedblockchain:*",
                "ssm:GetParameter",
                "ssm:GetParameters",
              ],
              resources: ["*"],
            }),
          ],
        }),
      },
    });

    // Bridge service definition
    this.bridgeService = new ecsPatterns.ApplicationLoadBalancedFargateService(
      this,
      "BridgeService",
      {
        cluster,
        taskImageOptions: {
          image: ecs.ContainerImage.fromAsset("../bridge"),
          containerPort: 50051,
          environment: {
            BRIDGE_PORT: "50051",
            FABRIC_NETWORK_ID: this.fabricNetwork.ref,
            COSMOS_NODE_URI: cosmosEndpoint,
            COSMOS_CHAIN_ID: "hybrid-chain",
          },
          logDriver: ecs.LogDrivers.awsLogs({
            streamPrefix: "bridge",
            logGroup,
          }),
          taskRole: bridgeTaskRole,
        },
        desiredCount: 2,
        publicLoadBalancer: true,
        securityGroups: [bridgeSecurityGroup],
        healthCheck: {
          enabled: true,
          path: "/health",
          interval: cdk.Duration.seconds(30),
          timeout: cdk.Duration.seconds(5),
        },
      }
    );

    // ============================================
    // Frontend Service (Fargate)
    // ============================================

    this.frontendService =
      new ecsPatterns.ApplicationLoadBalancedFargateService(
        this,
        "FrontendService",
        {
          cluster,
          taskImageOptions: {
            image: ecs.ContainerImage.fromAsset("../frontend", {
              file: "../frontend/Dockerfile",
            }),
            containerPort: 3000,
            environment: {
              REACT_APP_API_URL:
                this.bridgeService.loadBalancer.loadBalancerDnsName,
            },
            logDriver: ecs.LogDrivers.awsLogs({
              streamPrefix: "frontend",
              logGroup,
            }),
          },
          desiredCount: 2,
          publicLoadBalancer: true,
          listenerPort: 80,
        }
      );

    // ============================================
    // Outputs
    // ============================================

    new cdk.CfnOutput(this, "FabricNetworkId", {
      value: this.fabricNetwork.ref,
      description: "AWS Managed Blockchain Network ID",
    });

    new cdk.CfnOutput(this, "FabricMemberId", {
      value: this.fabricMember.ref,
      description: "AWS Managed Blockchain Member ID",
    });

    new cdk.CfnOutput(this, "BridgeServiceUrl", {
      value: `http://${this.bridgeService.loadBalancer.loadBalancerDnsName}`,
      description: "Bridge Service URL",
    });

    new cdk.CfnOutput(this, "FrontendUrl", {
      value: `http://${this.frontendService.loadBalancer.loadBalancerDnsName}`,
      description: "Frontend URL",
    });

    new cdk.CfnOutput(this, "CosmosEndpoint", {
      value: cosmosEndpoint,
      description: "Cosmos SDK RPC Endpoint",
    });
  }
}
