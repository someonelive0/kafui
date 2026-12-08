<template>
  <v-card flat>
    <v-card-title class="d-flex align-center pe-2">
      <v-icon icon="mdi-list-box-outline"></v-icon> &nbsp;
      {{ name }} Offsets list &nbsp; {{ offsets.length }}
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
      ><v-tooltip activator="parent" location="bottom">Filter by keyword</v-tooltip>
      </v-text-field>&nbsp;
      <v-tooltip text="Refresh" location="bottom">
        <template v-slot:activator="{ props }">
          <v-btn v-bind="props" icon="mdi-refresh" size="small" @click="refresh"></v-btn>&nbsp;
        </template>
      </v-tooltip>
    </v-card-title>


    <v-data-table
      :headers="headers"
      :items="offsets"
      :search="search"
      :loading="loading"
      :items-per-page="-1"
      density="compact"
      item-value="topic"
      hover
    >
      <template v-slot:item.actions="{ item }">
        <div class="d-flex ga-2 justify-end">
          <v-tooltip text="Change Offset" location="bottom">
            <template v-slot:activator="{ props }">
              <v-icon v-bind="props" color="indigo-darken-1" icon="mdi-pencil" size="small" @click="edit(item)"></v-icon>
            </template>
          </v-tooltip>
        </div>
      </template>

    </v-data-table>


    <v-dialog v-model="dialog" max-width="500">
      <v-card
        :subtitle="`${isEditing ? 'Set' : 'Create'} new commited offset of consumer group`"
        :title="`${isEditing ? 'Edit' : 'Add'} new commited offset of consumer group`"
      >
        <template v-slot:text>
          <v-row>
            <v-col cols="6">
              <v-text-field v-model="formModel.topic" label="Topic" disabled></v-text-field>
            </v-col>

            <v-col cols="6" md="6">
              <v-text-field v-model="formModel.partition" label="Partition" disabled></v-text-field>
            </v-col>

            <v-col cols="6" md="6">
              <v-text-field v-model="formModel.first_offset" label="First Offset" disabled></v-text-field>
            </v-col>

            <v-col cols="6" md="6">
              <v-text-field v-model="formModel.last_offset" label="Last Offset" disabled></v-text-field>
            </v-col>

            <v-col cols="12">
              <v-text-field :rules="[rules.required, rules.numeric]" label="New Offset" variant="outlined"
                v-model="formModel.committed_offset"></v-text-field>
            </v-col>
            <v-col cols="12">
              <small class="text-caption text-medium-emphasis">*New Offset must &gt; 'First Offset' and &lt; 'Last Offset'</small>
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
import { defineProps, onMounted, reactive, ref, shallowRef, toRef } from 'vue';
import { GetGroupOffset, SetGroupOffset } from "../wailsjs/go/backend/KafkaTool";
import { backend } from '../wailsjs/go/models';


const { name } = defineProps(['name']); // 可以简写 解构
const rules = {
  required: (value: string) => !!value || 'Field is required',
  numeric: (value: string) => (value && !isNaN(Number(formModel.value.committed_offset))) || 'Field must be numeric',
};

const headers: Array<object> = [
  { title: 'Topic', align: 'start', sortable: true, key: 'topic' },
  { title: 'Partition', align: 'end', key: 'partition' },
  { title: 'First Offset', align: 'end', key: 'first_offset' },
  { title: 'Last Offset', align: 'end', key: 'last_offset' },
  { title: 'Committed Offset', align: 'end', key: 'committed_offset' },
  { title: 'Actions', align: 'end', key: 'actions' },
];

let offsets: Array<backend.GroupOffset> = reactive([]);
let loading = ref(true);
let search = ref('');
let snackbar = ref(false);
let snacktext = '';
let snackcolor = 'deep-purple-darken-4';

// for edit group offset
const formModel = ref<backend.GroupOffset>(new backend.GroupOffset);
const dialog = shallowRef(false);
const isEditing = toRef(() => !!formModel.value.topic);


onMounted(() => {
  refresh();
});

const refresh = () => {
  loading.value = true; // why not work?

  GetGroupOffset(name).then((items: Array<backend.GroupOffset>) => {
    // console.log('Kafkatool.GetGroupOffset ', items);
    if (items != null) {
      offsets = items;
    }
    loading.value = false;
  }).catch((err: string) => {
    // console.error('Kafkatool.GetGroupOffset ', err);
    showSnackBar('Kafkatool.GetGroupOffset failed: '+ err, false);
    loading.value = false;
  });
}

const edit = (item: backend.GroupOffset) => {
  // const found = books.value.find(book => book.id === id)
  // console.log("edit item: " + item.topic);
  formModel.value = item;
  dialog.value = true;
}

const save = () => {
  // console.log("save item: " + formModel.value.topic);
  if (typeof formModel.value.committed_offset == 'string') {
    let tmp = formModel.value.committed_offset as string;
    tmp = tmp.trim();
    if (tmp.length == 0 || isNaN(Number(tmp)) ) {
      showSnackBar('Error: New Offset must be numeric!', false);
      return;
    }
    if (parseInt(tmp) < formModel.value.first_offset
      || parseInt(tmp) > formModel.value.last_offset) {
      showSnackBar('Error: New Offset ' + formModel.value.committed_offset + ' is less than [First Offset] or bigger than [Last Offset]!', false);
      return;
    }
    formModel.value.committed_offset = parseInt(tmp);
  }

  SetGroupOffset(name, formModel.value.topic, formModel.value.partition, formModel.value.committed_offset).then(() => {
    showSnackBar('set group offset "' + name + '" success!', true);
    dialog.value = false;
    refresh();
  }).catch((err: string) => {
    // console.error('Kafkatool.SetGroupOffset ', err);
    showSnackBar('set group offset "' + name + '" failed: ' + err, false);
  });
}

const showSnackBar = (text: string, success: boolean) => {
    snackbar.value = false;
    snacktext = text;
    snackcolor = success ? 'deep-purple-darken-4' : 'deep-orange-darken-3';
    snackbar.value = true;
}
</script>
