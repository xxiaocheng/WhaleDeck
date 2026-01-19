<template>
  <div class="containers">
    <!-- 操作栏 -->
    <div class="toolbar flex items-center justify-between mb-6">
      <div class="flex gap-3">
        <el-button type="primary" class="!rounded-lg !h-10" @click="openCreateDialog">
          <Plus :size="18" class="mr-2" />
          {{ $t('container.create') }}
        </el-button>
        <el-button class="!rounded-lg !h-10" @click="refreshContainers" :loading="loading">
          <RefreshCw :size="16" class="mr-2" :class="{'animate-spin': loading}" />
          {{ $t('common.refresh') }}
        </el-button>
      </div>
      <div class="flex items-center gap-3">
        <el-select v-model="filterStatus" clearable :placeholder="$t('common.status')" class="!w-32" @change="refreshContainers">
          <el-option value="running" :label="$t('container.running')" />
          <el-option value="exited" :label="$t('container.exited')" />
          <el-option value="paused" :label="$t('container.paused')" />
        </el-select>
        <el-input 
          v-model="searchKeyword" 
          :placeholder="$t('common.search')" 
          class="!w-64"
          clearable
          @clear="refreshContainers"
          @keyup.enter="refreshContainers"
        >
          <template #prefix>
            <Search :size="14" class="text-gray-400" />
          </template>
        </el-input>
      </div>
    </div>

    <!-- 容器列表 -->
    <el-card shadow="never" class="!border-gray-100 !rounded-xl overflow-hidden shadow-apple-sm">
      <el-table 
        :data="containers" 
        v-loading="loading" 
        style="width: 100%" 
        @selection-change="handleSelectionChange"
        :header-cell-style="{ background: '#F5F5F7', color: '#86868B', fontWeight: '600' }"
      >
        <el-table-column type="selection" width="55" />

        <!-- 容器信息：合并名称、ID、状态点 -->
        <el-table-column :label="$t('container.name')" min-width="240">
          <template #default="scope">
            <div class="flex items-start gap-3">
              <!-- 状态图标 -->
              <el-tooltip :content="scope.row.state" placement="top">
                <div class="mt-1.5 w-2.5 h-2.5 rounded-full flex-shrink-0" :class="{
                  'bg-green-500 shadow-[0_0_8px_rgba(34,197,94,0.4)]': scope.row.state === 'running',
                  'bg-gray-300': scope.row.state === 'exited' || scope.row.state === 'created',
                  'bg-yellow-500': scope.row.state === 'paused' || scope.row.state === 'restarting',
                  'bg-red-500': scope.row.state === 'dead'
                }"></div>
              </el-tooltip>
              
              <div class="flex flex-col min-w-0">
                <div class="flex items-center gap-2">
                   <button class="font-semibold text-gray-900 hover:text-blue-600 truncate transition-colors text-left" 
                    @click="showContainerDetails(scope.row)">
                    {{ scope.row.name }}
                  </button>
                </div>
                <!-- ID 显示 -->
                <div class="flex items-center gap-2 mt-0.5">
                  <span class="text-xs font-mono text-gray-400 bg-gray-50 px-1.5 py-0.5 rounded border border-gray-100">
                    {{ scope.row.id.substring(0, 12) }}
                  </span>
                </div>
              </div>
            </div>
          </template>
        </el-table-column>

        <!-- 镜像信息 -->
        <el-table-column :label="$t('image.name')" min-width="200">
           <template #default="scope">
             <div class="flex flex-col min-w-0">
               <el-tooltip :content="scope.row.image" placement="top" :show-after="500">
                 <span class="text-sm text-gray-700 font-medium truncate">{{ formatImageName(scope.row.image) }}</span>
               </el-tooltip>
               <span class="text-xs text-gray-400 bg-blue-50 text-blue-600 px-1.5 py-0.5 rounded-md self-start mt-1 max-w-full truncate border border-blue-100">
                 {{ formatImageTag(scope.row.image) }}
               </span>
             </div>
           </template>
        </el-table-column>

        <!-- 状态文本 -->
        <el-table-column :label="$t('common.status')" prop="status" min-width="150">
             <template #default="scope">
             <div class="flex flex-col">
               <span class="text-sm font-medium" :class="{
                 'text-green-600': scope.row.state === 'running',
                 'text-gray-500': scope.row.state === 'exited',
                 'text-yellow-600': scope.row.state === 'paused'
               }">{{ scope.row.state.toUpperCase() }}</span>
               <span class="text-xs text-gray-400 truncate" :title="scope.row.status">{{ scope.row.status }}</span>
             </div>
           </template>
        </el-table-column>

        <!-- 端口 -->
        <el-table-column :label="$t('common.ports')" min-width="180">
          <template #default="scope">
            <div v-if="scope.row.ports && scope.row.ports.length > 0" class="flex flex-col gap-1">
              <div v-for="port in scope.row.ports.slice(0, 2)" :key="port.containerPort" 
                class="text-xs text-gray-600 font-mono bg-gray-50 px-2 py-1 rounded border border-gray-200 inline-block w-fit">
                {{ port.hostIp === '0.0.0.0' ? '' : port.hostIp + ':' }}{{ port.hostPort }} -> {{ port.containerPort }}
              </div>
              <el-popover v-if="scope.row.ports.length > 2" placement="top" trigger="hover" width="auto">
                <template #reference>
                  <span class="text-xs text-blue-500 cursor-pointer hover:underline pl-1">+{{ scope.row.ports.length - 2 }} more</span>
                </template>
                <div class="flex flex-col gap-1">
                  <div v-for="port in scope.row.ports.slice(2)" :key="port.containerPort" 
                    class="text-xs text-gray-600 font-mono">
                    {{ port.hostIp === '0.0.0.0' ? '' : port.hostIp + ':' }}{{ port.hostPort }} -> {{ port.containerPort }}
                  </div>
                </div>
              </el-popover>
            </div>
            <span v-else class="text-gray-300">-</span>
          </template>
        </el-table-column>

        <!-- 创建时间 -->
        <el-table-column :label="$t('common.createdAt')" width="140">
          <template #default="scope">
            <el-tooltip :content="formatTime(scope.row.created, { format: { dateStyle: 'medium', timeStyle: 'medium' } })">
              <span class="text-sm text-gray-500">{{ formatFromNow(scope.row.created) }}</span>
            </el-tooltip>
          </template>
        </el-table-column>

        <!-- 操作 -->
        <el-table-column width="100" fixed="right">
          <template #header>
             <span class="sr-only">{{ $t('common.actions') }}</span>
          </template>
          <template #default="scope">
            <div class="flex items-center justify-end gap-1">
              <!-- 快捷操作：Start/Stop -->
              <el-tooltip :content="scope.row.state === 'running' ? $t('container.stop') : $t('container.start')" :enterable="false" :show-after="800">
                <button 
                  class="p-1.5 rounded-lg transition-colors"
                  :class="scope.row.state === 'running' 
                    ? 'text-orange-500 hover:bg-orange-50' 
                    : 'text-green-600 hover:bg-green-50'"
                  @click="scope.row.state === 'running' ? stopContainer(scope.row) : startContainer(scope.row)"
                >
                  <Square v-if="scope.row.state === 'running'" :size="16" fill="currentColor" class="opacity-80" />
                  <Play v-else :size="16" fill="currentColor" />
                </button>
              </el-tooltip>

              <!-- 更多操作下拉菜单 -->
               <el-dropdown trigger="click" @command="(cmd) => handleCommand(cmd, scope.row)">
                <button class="p-1.5 text-gray-400 hover:text-gray-600 hover:bg-gray-100 rounded-lg transition-colors">
                  <MoreHorizontal :size="18" />
                </button>
                <template #dropdown>
                  <el-dropdown-menu class="min-w-[120px]">
                    <el-dropdown-item command="terminal" :icon="TerminalSquare">
                      {{ $t('container.terminal') }}
                    </el-dropdown-item>
                    <el-dropdown-item command="logs" :icon="FileText">
                      {{ $t('container.logs') }}
                    </el-dropdown-item>
                    <el-dropdown-item command="restart" :icon="RotateCw" divided>
                      {{ $t('container.restart') }}
                    </el-dropdown-item>
                    <el-dropdown-item command="delete" :icon="Trash2" class="!text-red-500">
                      {{ $t('container.delete') }}
                    </el-dropdown-item>
                  </el-dropdown-menu>
                </template>
              </el-dropdown>
            </div>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <!-- 创建容器对话框 -->
    <el-dialog v-model="showCreateDialog" :title="$t('container.create')" width="600px" @close="resetCreateForm">
      <el-form ref="createFormRef" :model="createForm" :rules="createRules" label-width="100px">
        <el-form-item :label="$t('container.name')" prop="name">
          <el-input v-model="createForm.name" :placeholder="$t('container.name')" />
        </el-form-item>

        <el-form-item :label="$t('image.name')" prop="image">
          <el-select v-model="createForm.image" :placeholder="$t('image.name')" style="width: 100%" filterable>
            <el-option v-for="image in availableImages" :key="image.id" :label="image.label" :value="image.value" />
          </el-select>
        </el-form-item>

        <el-form-item :label="$t('common.ports')">
          <div class="port-mappings">
            <div v-for="(port, index) in createForm.ports" :key="index" class="port-mapping">
              <el-input v-model="port.host" :placeholder="$t('form.hostPort')" style="width: 120px;" />
              <span class="port-separator">:</span>
              <el-input v-model="port.container" :placeholder="$t('form.containerPort')" style="width: 120px;" />
              <el-button type="danger" size="small" @click="removePortMapping(index)"
                :disabled="createForm.ports.length === 1">
                {{ $t('common.delete') }}
              </el-button>
            </div>
            <el-button type="text" @click="addPortMapping">
              <Plus :size="14" class="mr-1" />
              {{ $t('form.addPortMapping') }}
            </el-button>
          </div>
        </el-form-item>

        <el-form-item :label="$t('form.envVars')">
          <div class="env-variables">
            <div v-for="(env, index) in createForm.environment" :key="index" class="env-variable">
              <el-input v-model="env.key" :placeholder="$t('form.key')" style="width: 150px;" />
              <span>=</span>
              <el-input v-model="env.value" :placeholder="$t('form.value')" style="width: 200px;" />
              <el-button type="danger" size="small" @click="removeEnvVariable(index)">{{ $t('common.delete') }}</el-button>
            </div>
            <el-button type="text" @click="addEnvVariable">
              <Plus :size="14" class="mr-1" />
              {{ $t('form.addEnvVar') }}
            </el-button>
          </div>
        </el-form-item>
        <!-- 挂载卷（多个），格式：/host/path:/container/path[:ro] -->
        <el-form-item :label="$t('common.volumes')">
          <div class="volumes">
            <div v-for="(v, idx) in createForm.volumes" :key="idx" class="volume-item">
              <el-input v-model="createForm.volumes[idx]" placeholder="/data:/var/www[:ro]" style="width: 360px;" />
              <el-button type="danger" size="small" class="ml-2" @click="removeVolume(idx)"
                :disabled="createForm.volumes.length === 1">{{ $t('common.delete') }}</el-button>
            </div>
            <el-button type="text" @click="addVolume">
              <Plus :size="14" class="mr-1" />
              {{ $t('common.volumes') }}
            </el-button>
          </div>
        </el-form-item>

        <!-- 执行命令 -->
        <el-form-item :label="$t('common.command')">
          <el-input v-model="createForm.command" :placeholder="$t('container.shellPlaceholder')" clearable />
        </el-form-item>

        <!-- 工作目录
        <el-form-item label="工作目录">
          <el-input v-model="createForm.workingDir" placeholder="/app" clearable />
        </el-form-item> -->

        <el-form-item :label="$t('form.restartPolicy')">
          <el-select v-model="createForm.restartPolicy">
            <el-option :label="$t('container.restartAlways')" value="always" />
            <el-option :label="$t('container.restartNo')" value="no" />
            <el-option :label="$t('container.restartUnlessStopped')" value="unless-stopped" />
            <el-option :label="$t('container.restartOnFailure')" value="on-failure" />
          </el-select>
        </el-form-item>
        <el-form-item :label="$t('form.runNow')">
          <el-switch v-model="createForm.runNow" />
        </el-form-item>
      </el-form>



      <template #footer>
        <el-button @click="showCreateDialog = false">{{ $t('common.cancel') }}</el-button>
        <el-button type="primary" @click="createContainer" :loading="creating">
          {{ $t('common.ok') }}
        </el-button>
      </template>
    </el-dialog>

    <!-- 容器详情对话框 -->
    <el-dialog v-model="showDetailsDialog" :title="$t('container.details') + ' - ' + (selectedContainer?.name || '')" width="90vw" style="max-width: 1200px;"
      @close="cleanupOnClose">
      <el-tabs v-model="activeDetailsTab">
        <el-tab-pane :label="$t('common.info')" name="info">
          <div v-if="containerDetails" class="container-details space-y-6">
            <!-- 基本信息 -->
            <section>
              <h3 class="text-sm font-bold text-gray-900 mb-3 flex items-center gap-2">
                <div class="w-1 h-4 bg-blue-500 rounded-full"></div>
                {{ $t('common.info') }}
              </h3>
              <div class="border border-gray-200 rounded-lg overflow-hidden text-sm">
                <div class="grid grid-cols-[120px_1fr_120px_1fr] border-b border-gray-100 last:border-0">
                  <div class="bg-gray-50 px-4 py-2.5 text-gray-500 font-medium flex items-center border-r border-gray-100">{{ $t('container.id') }}</div>
                  <div class="px-4 py-2.5 text-gray-900 font-mono flex items-center border-r border-gray-100">{{ containerDetails.id?.substring(0, 12) }}</div>
                  <div class="bg-gray-50 px-4 py-2.5 text-gray-500 font-medium flex items-center border-r border-gray-100">{{ $t('container.name') }}</div>
                  <div class="px-4 py-2.5 text-gray-900 flex items-center">{{ containerDetails.name?.replace(/^\//, '') }}</div>
                </div>
                
                <div class="grid grid-cols-[120px_1fr_120px_1fr] border-b border-gray-100 last:border-0">
                  <div class="bg-gray-50 px-4 py-2.5 text-gray-500 font-medium flex items-center border-r border-gray-100">{{ $t('image.name') }}</div>
                  <div class="px-4 py-2.5 text-gray-900 flex items-center border-r border-gray-100 truncate" :title="containerDetails.config?.Image">{{ containerDetails.config?.Image }}</div>
                  <div class="bg-gray-50 px-4 py-2.5 text-gray-500 font-medium flex items-center border-r border-gray-100">{{ $t('common.status') }}</div>
                  <div class="px-4 py-2.5 text-gray-900 flex items-center">
                    <span :class="{
                      'text-green-600 font-medium': containerDetails.state?.Running,
                      'text-gray-500': !containerDetails.state?.Running
                    }">{{ containerDetails.status }}</span>
                  </div>
                </div>

                <div class="grid grid-cols-[120px_1fr_120px_1fr] border-b border-gray-100 last:border-0">
                  <div class="bg-gray-50 px-4 py-2.5 text-gray-500 font-medium flex items-center border-r border-gray-100">{{ $t('common.createdAt') }}</div>
                  <div class="px-4 py-2.5 text-gray-900 flex items-center border-r border-gray-100">{{ formatTime(containerDetails.created) }}</div>
                   <div class="bg-gray-50 px-4 py-2.5 text-gray-500 font-medium flex items-center border-r border-gray-100">{{ $t('container.startedAt') }}</div>
                  <div class="px-4 py-2.5 text-gray-900 flex items-center">{{ containerDetails.state?.StartedAt ? formatTime(containerDetails.state.StartedAt) : '-' }}</div>
                </div>

                 <div class="grid grid-cols-[120px_1fr] border-b border-gray-100 last:border-0">
                  <div class="bg-gray-50 px-4 py-2.5 text-gray-500 font-medium flex items-center border-r border-gray-100">{{ $t('container.restartPolicy') }}</div>
                  <div class="px-4 py-2.5 text-gray-900 flex items-center">{{ containerDetails.hostConfig?.RestartPolicy?.Name || 'no' }}</div>
                </div>
              </div>
            </section>

            <!-- 网络信息 -->
            <section>
              <h3 class="text-sm font-bold text-gray-900 mb-3 flex items-center gap-2">
                <div class="w-1 h-4 bg-teal-500 rounded-full"></div>
                {{ $t('container.networkInfo') }}
              </h3>
              <div class="border border-gray-200 rounded-lg overflow-hidden text-sm">
                 <div class="grid grid-cols-[120px_1fr_120px_1fr] border-b border-gray-100 last:border-0">
                  <div class="bg-gray-50 px-4 py-2.5 text-gray-500 font-medium flex items-center border-r border-gray-100">{{ $t('container.networkMode') }}</div>
                  <div class="px-4 py-2.5 text-gray-900 flex items-center border-r border-gray-100">{{ containerDetails.hostConfig?.NetworkMode }}</div>
                  <div class="bg-gray-50 px-4 py-2.5 text-gray-500 font-medium flex items-center border-r border-gray-100">{{ $t('container.ipAddress') }}</div>
                  <div class="px-4 py-2.5 text-gray-900 flex items-center">
                    {{ containerDetails.networkSettings?.IPAddress ? `${containerDetails.networkSettings.IPAddress}/${containerDetails.networkSettings.IPPrefixLen}` : '-' }}
                  </div>
                </div>
              </div>
            </section>

             <!-- 命令 & 环境 -->
            <section>
              <h3 class="text-sm font-bold text-gray-900 mb-3 flex items-center gap-2">
                <div class="w-1 h-4 bg-purple-500 rounded-full"></div>
                运行配置
              </h3>
              <div class="border border-gray-200 rounded-lg overflow-hidden text-sm">
                 <div class="grid grid-cols-[120px_1fr] border-b border-gray-100 last:border-0">
                  <div class="bg-gray-50 px-4 py-2.5 text-gray-500 font-medium flex items-center border-r border-gray-100">{{ $t('container.entrypoint') }}</div>
                  <div class="px-4 py-2.5 text-gray-900 flex flex-wrap gap-1 items-center">
                     <span v-if="containerDetails.config?.Entrypoint?.length" class="flex flex-wrap gap-1">
                        <code v-for="(entry, index) in containerDetails.config.Entrypoint" :key="index" class="bg-gray-100 px-1.5 py-0.5 rounded text-xs text-purple-600 font-mono border border-gray-200">{{ entry }}</code>
                     </span>
                     <span v-else class="text-gray-400">-</span>
                  </div>
                </div>
                 <div class="grid grid-cols-[120px_1fr] border-b border-gray-100 last:border-0">
                  <div class="bg-gray-50 px-4 py-2.5 text-gray-500 font-medium flex items-center border-r border-gray-100">{{ $t('common.command') }}</div>
                  <div class="px-4 py-2.5 text-gray-900 flex flex-wrap gap-1 items-center">
                     <span v-if="containerDetails.config?.Cmd?.length" class="flex flex-wrap gap-1">
                        <code v-for="(cmd, index) in containerDetails.config.Cmd" :key="index" class="bg-gray-100 px-1.5 py-0.5 rounded text-xs text-blue-600 font-mono border border-gray-200">{{ cmd }}</code>
                     </span>
                     <span v-else class="text-gray-400">-</span>
                  </div>
                </div>
                 <div class="grid grid-cols-[120px_1fr] border-b border-gray-100 last:border-0">
                  <div class="bg-gray-50 px-4 py-2.5 text-gray-500 font-medium flex items-center border-r border-gray-100">{{ $t('container.workingDir') }}</div>
                  <div class="px-4 py-2.5 text-gray-900 font-mono">{{ containerDetails.config?.WorkingDir || '-' }}</div>
                </div>
              </div>
            </section>

            <!-- 端口信息 -->
            <section>
              <h3 class="text-sm font-bold text-gray-900 mb-3 flex items-center gap-2">
                <div class="w-1 h-4 bg-orange-500 rounded-full"></div>
                {{ $t('common.ports') }}
              </h3>
              <div class="bg-white border boundary-gray-200 rounded-lg p-4">
                <div v-if="containerDetails.ports.length > 0" class="flex flex-wrap gap-2">
                  <div v-for="(p, idx) in containerDetails.ports" :key="idx">
                    <el-tag size="default" type="primary" class="!text-sm !px-3 font-mono" effect="light">
                      {{ (p.hostIp || '0.0.0.0') + ':' + p.hostPort }}/{{ p.protocol }} → {{ p.containerPort }}
                    </el-tag>
                  </div>
                </div>
                <div v-else class="text-gray-400 text-sm py-2 text-center bg-gray-50 rounded border border-dashed border-gray-200">
                  {{ $t('container.noPorts') }}
                </div>
              </div>
            </section>

            <!-- 环境变量 -->
            <section>
              <h3 class="text-sm font-bold text-gray-900 mb-3 flex items-center gap-2">
                <div class="w-1 h-4 bg-green-500 rounded-full"></div>
                {{ $t('form.envVars') }}
              </h3>
              <div class="bg-gray-50 border border-gray-200 rounded-lg p-3 max-h-[300px] overflow-y-auto custom-scrollbar">
                <div v-if="containerDetails.config?.Env?.length" class="grid grid-cols-1 gap-2">
                  <div v-for="(env, index) in containerDetails.config.Env" :key="index" 
                    class="text-xs font-mono bg-white px-3 py-2 rounded border border-gray-200 break-all flex group hover:border-blue-300 transition-colors">
                    <span class="text-blue-600 font-semibold mr-1 select-all">{{ env.split('=')[0] }}</span>
                    <span class="text-gray-400 mr-1">=</span>
                    <span class="text-gray-700 select-all">{{ env.split('=').slice(1).join('=') }}</span>
                  </div>
                </div>
                <div v-else class="text-gray-400 text-sm py-2 text-center">
                  {{ $t('container.noEnvVars') }}
                </div>
              </div>
            </section>

            <!-- 挂载卷 -->
            <section>
               <h3 class="text-sm font-bold text-gray-900 mb-3 flex items-center gap-2">
                <div class="w-1 h-4 bg-pink-500 rounded-full"></div>
                {{ $t('common.volumes') }}
              </h3>
              <div class="bg-white border border-gray-200 rounded-lg overflow-hidden">
                <div v-if="containerDetails.mounts?.length">
                   <div v-for="(mount, index) in containerDetails.mounts" :key="index" 
                    class="p-3 border-b border-gray-100 last:border-0 hover:bg-gray-50 flex flex-col gap-1">
                      <div class="flex items-center gap-2 text-xs">
                        <span class="bg-pink-50 text-pink-600 px-1.5 py-0.5 rounded border border-pink-100 font-medium">Host</span>
                        <span class="font-mono text-gray-700 break-all">{{ mount.Source }}</span>
                      </div>
                      <div class="flex items-center gap-2 pl-0.5">
                         <div class="w-px h-3 bg-gray-300 ml-3"></div>
                      </div>
                      <div class="flex items-center gap-2 text-xs">
                        <span class="bg-blue-50 text-blue-600 px-1.5 py-0.5 rounded border border-blue-100 font-medium">Container</span>
                        <span class="font-mono text-gray-700 break-all">{{ mount.Destination }}</span>
                        <span class="ml-auto text-xs text-gray-400 bg-gray-100 px-1.5 rounded">{{ mount.RW ? 'RW' : 'RO' }}</span>
                      </div>
                   </div>
                </div>
                 <div v-else class="text-gray-400 text-sm py-4 text-center">
                    {{ $t('container.noVolumes') }}
                  </div>
              </div>
            </section>
          </div>
          <div v-else-if="selectedContainer" class="loading-container">
            <el-skeleton :rows="4" animated />
            <div class="loading-text">{{ $t('container.loadingDetails') }}</div>
          </div>
        </el-tab-pane>

        <el-tab-pane :label="$t('container.logs')" name="logs">
            <LogViewer
              :logs="logs"
              :loading="logsLoading"
              :following="followingLogs"
              v-model:tail="logTail"
              :is-compose="false"
              max-height="400px"
              @refresh="fetchLogs"
              @toggle-follow="toggleFollowLogs"
              @clear="clearLogs"
            />
        </el-tab-pane>

        <el-tab-pane :label="$t('container.files')" name="files">
           <FileBrowser 
              v-if="activeDetailsTab === 'files' && selectedContainer" 
              :container-id="selectedContainer.id" 
              style="height: 60vh; max-height: 600px; min-height: 400px;"
           />
        </el-tab-pane>

        <el-tab-pane :label="$t('container.stats')" name="stats">
          <div class="stats-container" v-show="activeDetailsTab === 'stats'">
            <el-row :gutter="20">
              <el-col :span="12">
                <el-card>
                  <div class="stat-header">
                    <div class="stat-label">{{ $t('dashboard.cpuUsage') }}</div>
                    <div class="stat-value">{{ containerStats.cpu?.toFixed(2) || 0 }}%</div>
                  </div>
                  <v-chart v-if="activeDetailsTab === 'stats'" class="stat-chart" :option="cpuChartOption" autoresize />
                </el-card>
              </el-col>
              <el-col :span="12">
                <el-card>
                  <div class="stat-header">
                    <div class="stat-label">{{ $t('dashboard.memoryUsage') }}</div>
                    <div class="stat-value">{{ formatBytes(containerStats.memory) }}</div>
                  </div>
                  <v-chart v-if="activeDetailsTab === 'stats'" class="stat-chart" :option="memChartOption" autoresize />
                </el-card>
              </el-col>
            </el-row>
          </div>
        </el-tab-pane>

        <el-tab-pane :label="$t('container.terminal')" name="terminal" v-if="selectedContainer?.state === 'running'">
          <div class="terminal-container">
            <div class="terminal-toolbar">
              <el-input v-model="terminalShell" size="small" :placeholder="$t('container.shellPlaceholder')" clearable :disabled="terminalConnected" style="width: 260px;" />
              <el-button size="small" @click="connectTerminal" :disabled="terminalConnected">
                <Plug :size="14" class="mr-2" />
                {{ terminalConnected ? $t('container.connected') : $t('container.connect') }}
              </el-button>
              <el-button size="small" @click="disconnectTerminal" :disabled="!terminalConnected">
                <X :size="14" class="mr-2" />
                {{ $t('container.disconnect') }}
              </el-button>
              <el-button size="small" @click="clearTerminal">
                <Trash :size="14" class="mr-2" />
                {{ $t('container.clear') }}
              </el-button>
            </div>
            <div class="terminal-content" ref="terminalContainer"></div>
          </div>
        </el-tab-pane>
      </el-tabs>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, nextTick, watch, onBeforeUnmount } from 'vue'
import { useRoute } from 'vue-router'
import { formatTime as fmtTime } from '../utils/format.js'
// xterm 终端
import { Terminal } from 'xterm'
import { FitAddon } from '@xterm/addon-fit'
import { WebLinksAddon } from '@xterm/addon-web-links'
import { Unicode11Addon } from '@xterm/addon-unicode11'
import 'xterm/css/xterm.css'
// 图表依赖
import * as echarts from 'echarts/core'
import { LineChart } from 'echarts/charts'
import { GridComponent, TooltipComponent, LegendComponent, DatasetComponent, DataZoomComponent } from 'echarts/components'
import { CanvasRenderer } from 'echarts/renderers'
import VChart from 'vue-echarts'
// 注册全局/局部组件

echarts.use([LineChart, GridComponent, TooltipComponent, LegendComponent, DatasetComponent, DataZoomComponent, CanvasRenderer])
import { useDockerStore } from '../stores/docker.js'
import {
  startContainer as apiStartContainer,
  stopContainer as apiStopContainer,
  restartContainer as apiRestartContainer,
  deleteContainer as apiDeleteContainer,
  createContainer as apiCreateContainer,
  getContainer,
  getContainerLogs,
  streamContainerLogs,
  getContainerStats,
  getImages,
  getImageInspect
} from '../api/docker.js'
import { ElMessage, ElMessageBox } from 'element-plus'
import LogViewer from '@/components/LogViewer.vue'
import FileBrowser from '@/components/FileBrowser.vue'
import { useLogStream } from '@/composables/useLogStream.js'
import { t as $t } from '@/utils/i18n'
import { 
  Play, Square, RotateCw, Trash2, MoreHorizontal, 
  Search, RefreshCw, X, Loader2, Maximize2, Move,
  Trash, Plug, TerminalSquare, FileText
} from 'lucide-vue-next'

const dockerStore = useDockerStore()

// 响应式数据
const loading = ref(false)
const filterStatus = ref('')
const searchKeyword = ref('')
const creating = ref(false)
const showCreateDialog = ref(false)
const availableImages = ref([])
const showDetailsDialog = ref(false)
const activeDetailsTab = ref('info')
const selectedContainers = ref([])
const selectedContainer = ref(null)
const containerDetails = ref(null)
const containerStats = ref({})
// 监控数据序列（初始一条）
const cpuSeries = ref([])
const memSeries = ref([])
const timeSeries = ref([])

const cpuChartOption = computed(() => ({
  tooltip: { trigger: 'axis' },
  grid: { left: 40, right: 16, top: 24, bottom: 28 },
  xAxis: { type: 'category', boundaryGap: false, data: timeSeries.value },
  yAxis: { type: 'value', axisLabel: { formatter: '{value} %' }, min: 0, max: 100 },
  series: [{ type: 'line', name: 'CPU', showSymbol: false, data: cpuSeries.value }]
}))

const memChartOption = computed(() => ({
  tooltip: { trigger: 'axis', valueFormatter: (v) => formatBytes(v) },
  grid: { left: 40, right: 16, top: 24, bottom: 28 },
  xAxis: { type: 'category', boundaryGap: false, data: timeSeries.value },
  yAxis: { type: 'value', axisLabel: { formatter: (v) => formatBytes(v) } },
  series: [{ type: 'line', name: 'Memory', showSymbol: false, data: memSeries.value }]
}))
const statsTimer = ref(null)

const { 
  logs, 
  loading: logsLoading, 
  following: followingLogs, 
  tail: logTail,
  fetchLogs, 
  clearLogs, 
  toggleFollow: toggleFollowLogs,
  stopFollowing: stopFollowingLogs,
  startFollowing: startFollowingLogs
} = useLogStream({
  fetchFn: (tail) => selectedContainer.value ? getContainerLogs(selectedContainer.value.id, tail) : Promise.reject('No container'),
  streamFn: (onMsg, onError, onClose) => selectedContainer.value ? streamContainerLogs(selectedContainer.value.id, onMsg, onError, onClose) : null,
  isCompose: false
})

const terminalConnected = ref(false)
const terminalWebSocket = ref(null)
const terminalContainer = ref(null)
  const terminalShell = ref('')
let xterm = null
let fitAddon = null
let linksAddon = null
let unicodeAddon = null

// ... existing definitions ...

// 创建容器表单
const createForm = ref({
  name: '',
  image: '',
  ports: [{ host: '', container: '' }],
  environment: [{ key: '', value: '' }],
  restartPolicy: 'always',
  runNow: false,
  volumes: [],
  command: '',
  workingDir: ''
})

const handleCommand = (command, container) => {
  switch (command) {
    case 'terminal':
      showContainerDetails(container)
      activeDetailsTab.value = 'terminal'
      break
    case 'logs':
      showContainerDetails(container)
      activeDetailsTab.value = 'logs'
      break
    case 'restart':
      restartContainer(container)
      break
    case 'delete':
      deleteContainer(container)
      break
  }
}

const createFormRef = ref()

const createRules = {
  name: [
    { required: true, message: $t('form.required'), trigger: 'blur' }
  ],
  image: [
    { required: true, message: $t('form.required'), trigger: 'blur' }
  ],
  volumes: [{
    validator: (_, __, cb) => {
      const bad = createForm.volumes.some(v => v && !v.includes(':'))
      bad ? cb(new Error($t('container.volumeFormatError'))) : cb()
    },
    trigger: 'blur'
  }]
}

function startStatsPolling() {
  stopStatsPolling()
  statsTimer.value = setInterval(() => {
    refreshStats()
  }, 5000)
}

function stopStatsPolling() {
  if (statsTimer.value) {
    clearInterval(statsTimer.value)
    statsTimer.value = null
  }
}

function formatBytes(bytes) {
  const value = typeof bytes === 'number' ? bytes : 0
  if (value <= 0) return '0 B'
  const units = ['B', 'KiB', 'MiB', 'GiB', 'TiB']
  const i = Math.min(Math.floor(Math.log(value) / Math.log(1024)), units.length - 1)
  const num = value / Math.pow(1024, i)
  return `${num.toFixed(num >= 100 ? 0 : num >= 10 ? 1 : 2)} ${units[i]}`
}

// 计算属性
const containers = computed(() => dockerStore.containers)

// 方法
const refreshContainers = async () => {
  loading.value = true
  try {
    const params = {}
    if (filterStatus.value) params.status = filterStatus.value
    if (searchKeyword.value) params.name = searchKeyword.value
    await dockerStore.fetchContainers(params)
  } finally {
    loading.value = false
  }
}

const loadAvailableImages = async () => {
  try {
    const response = await getImages()
    const images = response.data.data || []

    availableImages.value = images.map(image => {
      // 使用 repoTags[0] 作为显示文本，同时保存ID和标签
      const tag = image.repoTags && image.repoTags.length > 0 ? image.repoTags[0] : 'unknown:latest'
      return {
        id: image.id,
        label: tag,
        value: tag,  // 保持使用标签作为值，这样创建容器时更直观
        imageId: image.id  // 添加镜像ID字段，用于inspect API
      }
    })
  } catch (error) {
    console.error('Failed to load images:', error)
    ElMessage.error($t('common.operationFailed'))
    availableImages.value = []
  }
}

const formatImageName = (fullImage) => {
  if (!fullImage) return '-'
  const parts = fullImage.split(':')
  const repo = parts[0]
  // Get the last part of the repo path (e.g. library/ubuntu -> ubuntu)
  // const name = repo.split('/').pop() 
  // User might prefer full repo name if short, but let's keep it clean
  // If it's a long url like ghcr.io/xxx/yyy/zzz, maybe just show zzz?
  // Let's stick to full repo name for now but truncated via CSS, 
  // or maybe better: split by slash and take last 2 parts if length > 2
  return repo
}

const formatImageTag = (fullImage) => {
  if (!fullImage) return 'latest'
  const parts = fullImage.split(':')
  return parts.length > 1 ? parts[1] : 'latest'
}

const formatFromNow = (timestamp) => {
  if (!timestamp) return '-'
  const date = new Date(timestamp * 1000) // container.Created is unix timestamp seconds
  const now = new Date()
  const diff = (now - date) / 1000

  if (diff < 60) return 'Just now'
  if (diff < 3600) return `${Math.floor(diff / 60)} mins ago`
  if (diff < 86400) return `${Math.floor(diff / 3600)} hours ago`
  if (diff < 604800) return `${Math.floor(diff / 86400)} days ago`
  return fmtTime(date)
}

const handleSelectionChange = (selection) => {
  selectedContainers.value = selection
}

const openCreateDialog = async () => {
  showCreateDialog.value = true
  await loadAvailableImages()
}

const formatTime = (timestamp) => fmtTime(timestamp)

const startContainer = async (container) => {
  try {
    await apiStartContainer(container.id)
    ElMessage.success($t('container.startSuccess'))
    await refreshContainers()
  } catch (error) {
    if (!error.__shown) {
      ElMessage.error(error.normalizedMessage || $t('common.operationFailed'))
    }
  }
}

const stopContainer = async (container) => {
  try {
    await apiStopContainer(container.id)
    ElMessage.success($t('container.stopSuccess'))
    await refreshContainers()
  } catch (error) {
    if (!error.__shown) {
      ElMessage.error(error.normalizedMessage || $t('common.operationFailed'))
    }
  }
}

const restartContainer = async (container) => {
  try {
    await apiRestartContainer(container.id)
    ElMessage.success($t('container.restartSuccess'))
    await refreshContainers()
  } catch (error) {
    if (!error.__shown) {
      ElMessage.error(error.normalizedMessage || $t('common.operationFailed'))
    }
  }
}

const deleteContainer = async (container) => {
  try {
    await ElMessageBox.confirm(
      $t('container.confirmDelete', { name: container.name }),
      $t('common.confirm'),
      {
        confirmButtonText: $t('common.delete'),
        cancelButtonText: $t('common.cancel'),
        type: 'warning'
      }
    )

    const force = container.state === 'running'
    await apiDeleteContainer(container.id, force)
    ElMessage.success($t('container.deleteSuccess'))
    await refreshContainers()
  } catch (error) {
    if (error !== 'cancel') {
      if (!error.__shown) {
        ElMessage.error(error.normalizedMessage || $t('common.operationFailed'))
      }
    }
  }
}

const addPortMapping = () => {
  createForm.value.ports.push({ host: '', container: '' })
}

const removePortMapping = (index) => {
  createForm.value.ports.splice(index, 1)
}

const addEnvVariable = () => {
  createForm.value.environment.push({ key: '', value: '' })
}

const removeEnvVariable = (index) => {
  createForm.value.environment.splice(index, 1)
}

function addVolume() {
  const f = createForm.value
  if (!Array.isArray(f.volumes)) f.volumes = []
  f.volumes.push('')
}

function removeVolume(idx) {
  const f = createForm.value
  if (!Array.isArray(f.volumes)) return
  if (f.volumes.length > 1) f.volumes.splice(idx, 1)
}


const resetCreateForm = () => {
  createForm.value = {
    name: '',
    image: '',
    ports: [{ host: '', container: '' }],
    environment: [{ key: '', value: '' }],
    restartPolicy: 'no',
    volumes: [],
    runNow: false,
    command: '',
    workingDir: ''
  }
  createFormRef.value?.resetFields()
}

const createContainer = async () => {
  try {
    await createFormRef.value.validate()

    creating.value = true

    // 转换端口映射格式
    const ports = {}
    createForm.value.ports.forEach(port => {
      if (port.host && port.container) {
        ports[port.host] = port.container
      }
    })

    // 转换环境变量格式
    const environment = createForm.value.environment
      .filter(env => env.key && env.value)
      .map(env => `${env.key}=${env.value}`)

    const containerData = {
      name: createForm.value.name,
      image: createForm.value.image,
      ports,
      environment,
      restartPolicy: createForm.value.restartPolicy,
      runNow: createForm.value.runNow,
      volumes: (createForm.value.volumes || []).map(v => v.trim()).filter(Boolean),
      command: createForm.value.command.trim(),
      workingDir: createForm.value.workingDir.trim()
    }

    await apiCreateContainer(containerData)
    ElMessage.success($t('container.createSuccess'))
    showCreateDialog.value = false
    resetCreateForm()
    await refreshContainers()
  } catch (error) {
    if (!error.__shown) {
      ElMessage.error(error.normalizedMessage || $t('common.operationFailed'))
    }
  } finally {
    creating.value = false
  }
}

const showContainerDetails = async (container) => {
  selectedContainer.value = container
  showDetailsDialog.value = true
  activeDetailsTab.value = 'info'

  try {
    // 获取容器详细信息
    const detailsRes = await getContainer(container.id)
    const details = detailsRes?.data?.data
    containerDetails.value = details
  } catch (error) {
    console.error('Failed to load container details:', error)
    ElMessage.error($t('common.operationFailed'))
  }

  // 加载日志
  await fetchLogs()

  // 加载统计信息
  await refreshStats()
  // 初始化图表数据为单点
  if (containerStats.value && (typeof containerStats.value.cpu === 'number' || typeof containerStats.value.memory === 'number')) {
    const ts = containerStats.value.timestamp ? new Date(containerStats.value.timestamp) : new Date()
    const label = `${ts.getHours().toString().padStart(2, '0')}:${ts.getMinutes().toString().padStart(2, '0')}:${ts.getSeconds().toString().padStart(2, '0')}`
    timeSeries.value = [label]
    cpuSeries.value = [Number(containerStats.value.cpu || 0)]
    memSeries.value = [Number(containerStats.value.memory || 0)]
  } else {
    const now = new Date()
    const label = `${now.getHours().toString().padStart(2, '0')}:${now.getMinutes().toString().padStart(2, '0')}:${now.getSeconds().toString().padStart(2, '0')}`
    timeSeries.value = [label]
    cpuSeries.value = [0]
    memSeries.value = [0]
  }
}

// Logs logic handled by useLogStream composable

const refreshStats = async () => {
  if (!selectedContainer.value) return

  try {
    const res = await getContainerStats(selectedContainer.value.id)
    const data = res?.data?.data || {}
    containerStats.value = {
      cpu: typeof data.cpu === 'number' ? data.cpu : 0,
      memory: typeof data.memory === 'number' ? data.memory : 0,
      timestamp: data.timestamp
    }
    // 追加到序列
    const ts = data.timestamp ? new Date(data.timestamp) : new Date()
    const label = `${ts.getHours().toString().padStart(2, '0')}:${ts.getMinutes().toString().padStart(2, '0')}:${ts.getSeconds().toString().padStart(2, '0')}`
    timeSeries.value = [...timeSeries.value, label]
    cpuSeries.value = [...cpuSeries.value, Number(containerStats.value.cpu || 0)]
    memSeries.value = [...memSeries.value, Number(containerStats.value.memory || 0)]
    // 限制点数，避免无限增长
    const MAX_POINTS = 60
    if (timeSeries.value.length > MAX_POINTS) {
      timeSeries.value.splice(0, timeSeries.value.length - MAX_POINTS)
      cpuSeries.value.splice(0, cpuSeries.value.length - MAX_POINTS)
      memSeries.value.splice(0, memSeries.value.length - MAX_POINTS)
    }
  } catch (error) {
    console.error('Failed to load stats:', error)
    containerStats.value = {}
  }
}

const connectTerminal = () => {
  if (!selectedContainer.value) return

  // 自动选择 ws/wss；拼接可选 shell 查询参数
  const scheme = window.location.protocol === 'https:' ? 'wss' : 'ws'
  const query = terminalShell.value ? `?shell=${encodeURIComponent(terminalShell.value)}` : ''
  const wsUrl = `${scheme}://${window.location.host}/api/v1/containers/${selectedContainer.value.id}/terminal${query}`
  terminalWebSocket.value = new WebSocket(wsUrl)

  terminalWebSocket.value.onopen = () => {
    terminalConnected.value = true
    // 初始化 xterm
    if (!xterm) {
      xterm = new Terminal({
        fontFamily: 'Menlo, Monaco, Consolas, "Courier New", monospace',
        fontSize: 13,
        theme: { background: '#1e1e1e' },
        cursorBlink: true,
        convertEol: true,
        allowProposedApi: true,
      })
      fitAddon = new FitAddon()
      linksAddon = new WebLinksAddon()
      unicodeAddon = new Unicode11Addon()
      xterm.loadAddon(fitAddon)
      xterm.loadAddon(linksAddon)
      xterm.loadAddon(unicodeAddon)
      xterm.unicode.activeVersion = '11'
      xterm.open(terminalContainer.value)
      fitAddon.fit()
      // 通知后端终端尺寸
      try {
        const payload = JSON.stringify({ type: 'resize', rows: xterm.rows, cols: xterm.cols })
        terminalWebSocket.value.send(payload)
      } catch {}
      // 将本地键入转发为 JSON input
      xterm.onData((data) => {
        if (terminalWebSocket.value && terminalConnected.value) {
          const payload = JSON.stringify({ type: 'input', data })
          terminalWebSocket.value.send(payload)
        }
      })
      // 监听窗口尺寸变化，适配
      window.addEventListener('resize', handleTerminalResize)
    } else {
      // 复用已有实例（确保附着到当前容器）
      try { xterm.open(terminalContainer.value) } catch {}
      xterm.clear()
      fitAddon?.fit()
      try {
        const payload = JSON.stringify({ type: 'resize', rows: xterm.rows, cols: xterm.cols })
        terminalWebSocket.value.send(payload)
      } catch {}
    }
    xterm.writeln('\x1b[36m' + $t('container.connect') + '...\x1b[0m')
  }

  terminalWebSocket.value.onmessage = (event) => {
    const raw = event.data
    try {
      const msg = JSON.parse(raw)
      if (msg && msg.type) {
        if (msg.type === 'output') {
          xterm.write(msg.data ?? '')
        } else if (msg.type === 'error') {
          xterm.write(`\r\n\x1b[31m${String(msg.data ?? '')}\x1b[0m\r\n`)
          // 弹窗并断开，标记失败
          ElMessage.error(String(msg.data || $t('common.operationFailed')))
          disconnectTerminal()
        } else if (msg.type === 'system') {
          xterm.write(`\r\n\x1b[36m${String(msg.data ?? '')}\x1b[0m\r\n`)
        }
      } else {
        xterm.write(String(raw))
      }
    } catch (e) {
      xterm.write(String(raw))
    }
  }

  terminalWebSocket.value.onclose = () => {
    terminalConnected.value = false
    if (xterm) xterm.writeln('\r\n\x1b[36m' + $t('container.disconnect') + '\x1b[0m')
    terminalWebSocket.value = null
  }

  terminalWebSocket.value.onerror = (error) => {
    console.error('Terminal WebSocket error:', error)
    if (xterm) xterm.writeln('\r\n\x1b[31m' + $t('error.networkError') + '\x1b[0m')
    terminalConnected.value = false
    terminalWebSocket.value = null
  }
}

const disconnectTerminal = () => {
  if (terminalWebSocket.value) {
    try {
      if (terminalWebSocket.value.readyState === WebSocket.OPEN || terminalWebSocket.value.readyState === WebSocket.CONNECTING) {
        terminalWebSocket.value.close(1000, 'client close')
      } else {
        terminalWebSocket.value.close()
      }
    } catch {}
    terminalWebSocket.value = null
  }
  terminalConnected.value = false
  // 清理事件监听与 xterm，避免二次连接无响应
  try { window.removeEventListener('resize', handleTerminalResize) } catch {}
  if (xterm) {
    try { xterm.dispose() } catch {}
  }
  xterm = null
  fitAddon = null
  linksAddon = null
  unicodeAddon = null
}

const clearTerminal = () => {
  if (xterm) xterm.clear()
}

function appendTerminalOutput(text, type = 'output') {
  if (!text) return
  const parts = String(text).split('\n')
  parts.forEach((line, index) => {
    if (index === parts.length - 1 && line === '') return
    terminalLines.value.push({ type, text: line })
  })
  // 自动滚动到底部
  nextTick(() => {
    if (terminalOutput.value) {
      terminalOutput.value.scrollTop = terminalOutput.value.scrollHeight
    }
  })
}

function handleTerminalResize() {
  if (!fitAddon || !xterm) return
  fitAddon.fit()
  // 尺寸变更可通知后端（可选）
}



// 根据镜像默认配置预填表单
const prefillFromImageDefaults = async (imageId) => {
  try {
    const imageInspectRes = await getImageInspect(imageId)
    const imageConfig = imageInspectRes.data.data.Config

    if (imageConfig) {
      // 预填环境变量（不覆盖用户已经填写的）
      if (imageConfig.Env && imageConfig.Env.length > 0) {
        const newEnvVars = []
        imageConfig.Env.forEach(envStr => {
          const [key, value] = envStr.split('=')
          if (key && value) {
            // 检查是否已经存在这个环境变量
            const exists = createForm.value.environment.some(env => env.key === key)
            if (!exists) {
              newEnvVars.push({ key, value })
            }
          }
        })
        // 如果当前环境变量为空，则全部添加；否则只添加新的
        if (createForm.value.environment.length === 1 && !createForm.value.environment[0].key) {
          createForm.value.environment = newEnvVars.length > 0 ? newEnvVars : [{ key: '', value: '' }]
        } else {
          createForm.value.environment.push(...newEnvVars)
        }
      }

      // 预填端口映射（基于ExposedPorts）
      if (imageConfig.ExposedPorts && Object.keys(imageConfig.ExposedPorts).length > 0) {
        const newPorts = []
        Object.keys(imageConfig.ExposedPorts).forEach(portStr => {
          const containerPort = portStr.split('/')[0] // 去掉协议部分，如 "80/tcp" -> "80"
          if (containerPort) {
            // 检查是否已经存在这个容器端口
            const exists = createForm.value.ports.some(port => port.container === containerPort)
            if (!exists) {
              newPorts.push({ host: containerPort, container: containerPort })
            }
          }
        })
        // 如果当前端口为空，则全部添加；否则只添加新的
        if (createForm.value.ports.length === 1 && !createForm.value.ports[0].host && !createForm.value.ports[0].container) {
          createForm.value.ports = newPorts.length > 0 ? newPorts : [{ host: '', container: '' }]
        } else {
          createForm.value.ports.push(...newPorts)
        }
      }

      // 预填工作目录
      if (imageConfig.WorkingDir && !createForm.value.workingDir) {
        createForm.value.workingDir = imageConfig.WorkingDir
      }

      ElMessage.success('已根据镜像默认配置预填表单')
    }
  } catch (error) {
    console.error('Failed to inspect image:', error)
    // 不显示错误消息，避免干扰用户体验
  }
}

const cleanupOnClose = () => {
  // 停止日志跟踪
  stopFollowingLogs()
  // 断开终端连接
  disconnectTerminal()
  // 移除窗口监听，释放 xterm
  try { window.removeEventListener('resize', handleTerminalResize) } catch {}
  // 彻底释放终端，下次打开时重新创建
  if (xterm) {
    try { xterm.dispose() } catch {}
    xterm = null
  }
  fitAddon = null
  linksAddon = null
  unicodeAddon = null
  // 停止统计轮询
  stopStatsPolling()
  // 清空数据
  // 清空数据
  clearLogs()
  containerStats.value = {}
  containerDetails.value = null
  timeSeries.value = []
  cpuSeries.value = []
  memSeries.value = []
  selectedContainer.value = null
}

// 生命周期
onMounted(async () => {
  await refreshContainers()
})

// 监听镜像选择变化，自动获取镜像默认配置
watch(() => createForm.value.image, async (newImageTag, oldImageTag) => {
  if (newImageTag && newImageTag !== oldImageTag && showCreateDialog.value) {
    // 根据镜像标签找到对应的镜像ID
    const selectedImage = availableImages.value.find(img => img.value === newImageTag)
    if (selectedImage && selectedImage.imageId) {
      await prefillFromImageDefaults(selectedImage.imageId)
    }
  }
})

// 当详情框打开且切换到"资源监控"标签时开始轮询；其它情况停止
watch([showDetailsDialog, activeDetailsTab, selectedContainer], ([visible, tab, container]) => {
  if (visible && tab === 'stats' && container) {
    refreshStats()
    startStatsPolling()
    // 延迟强制触发 window resize，修复 ECharts 初次宽高为 0 的问题
    setTimeout(() => window.dispatchEvent(new Event('resize')), 50)
  } else {
    stopStatsPolling()
  }
})

onBeforeUnmount(() => {
  stopStatsPolling()
})

// 支持从镜像页跳转并预填镜像
const route = useRoute()
watch(
  () => route.query.fromImage,
  async (imageTag) => {
    if (typeof imageTag === 'string' && imageTag) {
      // 打开创建对话框并预填镜像
      await openCreateDialog()
      createForm.value.image = imageTag
    }
  },
  { immediate: true }
)
</script>

<style scoped>
.containers {
  padding: 0;
}

.toolbar {
  margin-bottom: 16px;
  display: flex;
  gap: 12px;
}

.status-indicator {
  display: flex;
  justify-content: center;
  align-items: center;
}

.status-dot {
  width: 12px;
  height: 12px;
  border-radius: 50%;
  background-color: #ddd;
}

.status-dot.running {
  background-color: #67c23a;
  box-shadow: 0 0 6px rgba(103, 194, 58, 0.5);
}

.status-dot.stopped {
  background-color: #909399;
}

.status-dot.paused {
  background-color: #e6a23c;
}

.port-tag {
  margin-right: 4px;
  margin-bottom: 2px;
}

.no-ports {
  color: #c0c4cc;
}

.port-mappings,
.env-variables {
  width: 100%;
}

.port-mapping,
.env-variable {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 8px;
}

.port-separator {
  font-weight: bold;
  color: #606266;
}

.container-details {
  margin-bottom: 20px;
}

.logs-container {
  height: 400px;
  display: flex;
  flex-direction: column;
}

.logs-toolbar {
  margin-bottom: 12px;
  display: flex;
  gap: 8px;
}

.logs-content {
  flex: 1;
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  overflow: auto;
  background-color: #000;
  color: #fff;
  padding: 12px;
}

.logs-text {
  margin: 0;
  font-family: 'Courier New', monospace;
  font-size: 12px;
  line-height: 1.4;
  white-space: pre-wrap;
  word-break: break-all;
}

.no-logs {
  color: #909399;
  text-align: center;
  padding: 20px;
}

.stats-container {
  padding: 20px 0;
}

.stat-header {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  margin-bottom: 8px;
}

.stat-item {
  text-align: center;
  padding: 20px;
}

.stat-chart {
  height: 220px;
}

.stat-label {
  font-size: 14px;
  color: #909399;
  margin-bottom: 8px;
}

.stat-value {
  font-size: 28px;
  font-weight: bold;
  color: #303133;
}

.el-button-group {
  display: flex;
  gap: 4px;
}

.el-button-group .el-button {
  margin-left: 0;
}

/* 终端样式 */
.terminal-container {
  height: 400px;
  display: flex;
  flex-direction: column;
}

.terminal-toolbar {
  margin-bottom: 12px;
  display: flex;
  gap: 8px;
}

.terminal-content {
  flex: 1;
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  background-color: #1e1e1e;
  overflow: hidden;
}

.volume-tag {
  display: block;
  /* 独占一行 */
  margin: 6px 5px;
  /* 上下间距 */
  padding: 6px 0px;
  /* 内边距，增加可点击区域 */
  background-color: #f4f6f8;
  /* 淡灰背景，更突出 */
  border-radius: 6px;
  /* 圆角 */
  color: #409eff;
  /* Element Plus 默认主题色 */
  font-family: monospace;
  /* 等宽字体，路径对齐好看 */
}

/* 容器详情样式 */
.detail-card {
  margin-bottom: 16px;
}

.detail-card .el-card__header {
  padding: 12px 20px;
  background-color: #fafafa;
  border-bottom: 1px solid #ebeef5;
  font-weight: 600;
}

.container-details .el-row {
  margin-bottom: 0;
}

.container-id {
  font-family: monospace;
  font-size: 13px;
}

/* 端口映射样式 */
.ports-list {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.port-item {
  margin-bottom: 8px;
}

.port-item .el-tag {
  font-family: monospace;
  font-size: 13px;
}

/* 环境变量样式 */
.env-list {
  display: grid;
  /* grid-template-columns: repeat(auto-fit, minmax(300px, 1fr)); */
  gap: 12px;
  max-height: 300px;
  overflow-y: auto;
}

.env-item {
  margin-bottom: 0;
}

.env-tag {
  width: 100%;
  display: flex;
  align-items: center;
  font-family: monospace;
  font-size: 12px;
  min-height: 24px;
  padding: 4px 8px;
}

.env-key {
  font-weight: 600;
  color: #409eff;
}

.env-separator {
  margin: 0 4px;
  color: #909399;
}

.env-value {
  color: #606266;
  word-break: break-all;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

/* 数据卷样式 */
.volumes-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
  max-height: 300px;
  overflow-y: auto;
}

.volume-item {
  margin-bottom: 0;
}

.volume-tag {
  width: 100%;
  display: flex;
  align-items: center;
  font-family: monospace;
  font-size: 12px;
  min-height: 24px;
  padding: 4px 8px;
}

.volume-source {
  color: #e6a23c;
  font-weight: 600;
}

.volume-separator {
  margin: 0 4px;
  color: #909399;
}

.volume-destination {
  color: #67c23a;
  font-weight: 600;
}

.volume-mode {
  margin-left: 4px;
  color: #909399;
}

.no-data {
  color: #909399;
  font-style: italic;
  text-align: center;
  padding: 20px;
}

.loading-container {
  text-align: center;
  padding: 60px 0;
}
</style>