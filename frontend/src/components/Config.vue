<template>
  <v-card flat>
    <v-card-title class="d-flex align-center pe-2">
      <v-icon icon="mdi-list-box-outline"></v-icon> &nbsp;
        {{ card_title }}
      <v-spacer></v-spacer>
      <v-text-field
        v-model="search"
        label="Filter"
        prepend-inner-icon="mdi-filter-outline"
        variant="outlined"
        hide-details
        single-line
        density="compact"
        clearable
        ><v-tooltip activator="parent" location="bottom">
          Filter by keyword
        </v-tooltip>
      </v-text-field>&nbsp;
      <v-tooltip text="Refresh" location="bottom">
        <template v-slot:activator="{ props }">
          <v-btn v-bind="props" icon="mdi-refresh" size="small" @click="refresh"></v-btn>
        </template>
      </v-tooltip>
    </v-card-title>

    <v-data-table
      v-model:sort-by="sortBy"
      :headers="headers"
      :items="configs"
      :search="search"
      :loading="loading"
      :items-per-page="-1"
      item-value="config_name"
      density="compact"
      hover
    >
    <template v-slot:item="{ item }">
      <tr :class="getRowClass(item)"
        @click="rowClicked(item)">
        <td>{{ item.config_name }}</td>
        <td>{{ item.config_value }}</td>
        <td>{{ item.readonly }}</td>
        <td>{{ item.is_default }}</td>
        <td>{{ item.is_sensitive }}</td>
        <td class="d-flex ga-2 justify-end">
          <v-tooltip text="Edit" location="bottom">
            <template v-slot:activator="{ props }">
              <v-icon v-bind="props" color="medium-emphasis" icon="mdi-pencil" size="small"
                @click="edit(item)"></v-icon>
            </template>
          </v-tooltip>
        </td>
      </tr>
    </template>
    <template #bottom>
      <!-- Leave this slot empty to hide pagination controls -->
    </template>
    </v-data-table>

    <v-dialog v-model="dialog" max-width="500">
      <v-card
        :subtitle="`${isEditing ? 'Set' : 'Create'} config item of ${title}`"
        :title="`${isEditing ? 'Edit' : 'Add'} config item of ${title}`"
      >
        <template v-slot:text>
          <v-row>
            <v-col cols="6">
              <v-text-field v-model="formModel.topic" label="Object" color="black" disabled>
              </v-text-field>
            </v-col>

            <v-col cols="6" md="6">
              <v-text-field v-model="formModel.config_name" label="Config Name" disabled>
              </v-text-field>
            </v-col>

            <v-col cols="12">
              <v-text-field v-model="formModel.config_value" label="Config Value" 
                variant="outlined" @keyup.enter="handleEnterKey">
              </v-text-field>
            </v-col>

          </v-row>
        </template>

        <v-divider></v-divider>

        <v-card-actions class="bg-surface-light">
          <v-btn text="Cancel" variant="plain" @click="dialog = false"></v-btn>
          <v-spacer></v-spacer>
          <v-btn text="Save" variant="outlined" 
            prepend-icon="mdi-check-circle" color="blue-darken-4"
            @click="save"></v-btn>
        </v-card-actions>
      </v-card>
    </v-dialog>
  </v-card>

  <v-snackbar v-model="snackbar" timeout=4000 :color="snackcolor" elevation="24">
    {{ snacktext }}
    <template v-slot:actions>
      <v-btn color="grey" variant="text" @click="snackbar = false">Close</v-btn>
    </template>
  </v-snackbar>
</template>


<script setup lang="ts">
import { defineProps, onMounted, reactive, ref, shallowRef, toRef } from "vue";
import { GetBrokerConfig, GetClusterConfig, GetTopicConfig, SetBrokerConfig, SetClusterConfig, SetTopicConfig } from "../wailsjs/go/backend/KafkaTool";
import { backend } from "../wailsjs/go/models";


let { title, name } = defineProps(['title', 'name']); // 可以简写 解构
const card_title = 'Configs of ' + title + ' "' + name + '"';

const headers: Array<object> = [
  { title: 'Name', align: 'start', sortable: true, key: 'config_name' },
  { title: 'Value', align: 'end', key: 'config_value' },
  // { title: 'Type', align: 'end', key: 'config_type' },
  // { title: 'Source', align: 'end', key: 'config_source' },
  { title: 'readonly', align: 'end', key: 'readonly' },
  { title: 'is_default', align: 'end', key: 'is_default' },
  { title: 'is_sensitive', align: 'end', key: 'is_sensitive' },
];
let configs: Array<backend.ConfigEntry> = reactive([]);
let loading = ref(true);
let search = ref('');
const sortBy = ref<Array<{ key: string; order: 'asc' | 'desc' }>>([{ key: 'config_name', order: 'asc' }]);
let snackbar = ref(false);
let snacktext = '';
let snackcolor = 'deep-purple-darken-4';

// for edit group offset
const formModel = ref<{topic: string; config_name: string; config_value: string}>({
  topic: '',
  config_name: '',
  config_value: '',
});
const dialog = shallowRef(false);
const isEditing = toRef(() => !!formModel.value.topic);


onMounted(() => {
  refresh();
});

const refresh = () => {
  loading.value = true;
  let getConf = null;
  if (title == 'topic') {
    getConf = GetTopicConfig;
  } else if (title == 'broker') {
    getConf = GetBrokerConfig;
  } else if (title == 'cluster') {
    getConf = GetClusterConfig;
  } else {
    console.error('unknow title ', title);
    return;
  }
  
  // console.log(title, name);
  getConf(name.toString()).then((items: Array<backend.ConfigEntry>) => {
    // console.log('Kafkatool.getConf ', title, items);
    configs = items;
    loading.value = false;
  }).catch((err: string) => {
    // console.error('Kafkatool.GetTopicConfig ', err);
    showSnackBar('get configs of ' + name.toString() + ' failed: ' + err, false);
    loading.value = false;
  });
}

const edit = (item: backend.ConfigEntry) => {
  // const found = books.value.find(book => book.id === id)
  // console.log("edit item: " + item.topic);
  formModel.value.config_name = item.config_name;
  formModel.value.config_value = item.config_value
  formModel.value.topic = name.toString();
  dialog.value = true;
}

const handleEnterKey = () => {
  save();
}

const save = () => {
  // console.log("save item: " + formModel.value.topic);
  formModel.value.config_value = formModel.value.config_value.trim();
  if (formModel.value.config_value.length == 0) {
    showSnackBar('Error: New config value can not be empty!', false);
    return;
  }

  let setConf = null;
  if (title == 'topic') {
    setConf = SetTopicConfig;
  } else if (title == 'broker') {
    setConf = SetBrokerConfig;
  } else if (title == 'cluster') {
    setConf = SetClusterConfig;
  } else {
    console.error('unknow title ', title);
    return;
  }

  setConf(formModel.value.topic, formModel.value.config_name, formModel.value.config_value ).then(() => {
    showSnackBar('set config ' + name + ' success!', true);
    dialog.value = false;
    refresh();
  }).catch((err: string) => {
    showSnackBar('set config ' + name + ' failed: ' + err, false);
  });

}

let selectedRowName = 'compression.type';
const rowClicked = (row: backend.ConfigEntry) => {
  // console.log("Clicked item: ", row.config_name)
  selectedRowName = row.config_name;
}

const getRowClass = (row: backend.ConfigEntry) => {
  // console.log("getRowClass: ", row.config_name)
  // if (selectedRowName == row.config_name) {
  if (row.readonly === false) {
    return 'highlight';
  }
  return '';
}

const showSnackBar = (text: string, success: boolean) => {
    snackbar.value = false;
    snacktext = text;
    snackcolor = success ? 'deep-purple-darken-4' : 'deep-orange-darken-3';
    snackbar.value = true;
}
</script>

<style>
/* 隔列变色 */
.v-table tbody tr td:nth-child(even) {
  background-color: rgba(250, 250, 250, 0.6);
}
.v-table tbody tr td:nth-child(odd) {
  background-color: rgba(244, 245, 245, 0.9);
}

/* 隔行变色 */
/* .v-table tbody tr:nth-child(even) {
  background-color: rgba(250, 250, 250, 0.55);
}

.v-table tbody tr:nth-child(odd) {
  background-color: rgba(244, 245, 245, 0.865);
} */

.highlight {
  background-color: rgba(180, 180, 4, 0.765);
}
</style>
