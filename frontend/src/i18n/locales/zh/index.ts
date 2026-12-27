import adminAccessKeys from './adminAccessKeys'
import mcp from './mcp'
import landing from './landing'
import common from './common'
import dashboard from './dashboard'
import channelMonitorV2 from './channelMonitorV2'
import groupMonitor from './groupMonitor'
import games from './games'
import iqTest from './iqTest'
import batchImage from './batchImage'
import admin from './admin'
import misc from './misc'

export default {
  adminAccessKeys,
  mcp,
  ...landing,
  ...common,
  ...dashboard,
  ...channelMonitorV2,
  ...groupMonitor,
  ...games,
  ...iqTest,
  ...batchImage,
  admin,
  ...misc,
}
