<template>
  <v-container fluid class="pa-1 ma-1">
    <v-row align="center" justify="start">
      <v-col cols="auto">
        <v-card
          class="mx-auto"
          max-width="344" min-width="300"
          subtitle="Metadata"
          title="Cluster"
          hover
        >
          <template v-slot:prepend>
            <v-icon color="purple-darken-2" icon="mdi-lan"></v-icon>
          </template>
          <template v-slot:append>
            <v-icon :color="iconclass" :icon="iconok"></v-icon>
          </template>
          <v-card-text>Cluster ID: {{ globalMetadata.ClusterID }}</v-card-text>
          <v-card-text>Controller: {{ controller }}</v-card-text>
        </v-card>
      </v-col>

      <v-col cols="auto">
        <v-card
          class="mx-auto"
          max-width="344" min-width="300"
          subtitle="Number of brokers"
          title="Brokers"
          hover
        >
          <template v-slot:prepend>
            <v-icon color="orange-darken-2" icon="mdi-server"></v-icon>
          </template>
          <template v-slot:append>
            <v-icon :color="iconclass" :icon="iconok"></v-icon>
          </template>
          <v-card-text>Total: {{ globalBrokers.length }}</v-card-text>
          <v-card-actions>
            <v-btn color="teal-accent-4" variant="text" @click="gotoRoute('Brokers')">
              Learn More
            </v-btn>
          </v-card-actions>
        </v-card>
      </v-col>
    </v-row>

    <v-row align="center" justify="start">
      <v-col cols="auto">
        <v-card
          class="mx-auto"
          max-width="344" min-width="300"
          subtitle="Number of topics"
          title="Topics"
          hover
        >
          <template v-slot:prepend>
            <v-icon color="primary" icon="mdi-format-list-bulleted"></v-icon>
          </template>
          <template v-slot:append>
            <v-icon :color="iconclass" :icon="iconok"></v-icon>
          </template>
          <v-card-text>Total: {{ globalTopicNames.length }}</v-card-text>
          <v-card-actions>
            <v-btn color="teal-accent-4" variant="text" @click="gotoTopics">
              Learn More
            </v-btn>
          </v-card-actions>
        </v-card>
      </v-col>

      <v-col cols="auto">
        <v-card
          class="mx-auto"
          max-width="344" min-width="300"
          subtitle="Number of consumer groups"
          title="Consumer Groups"
          hover
        >
          <template v-slot:prepend>
            <v-icon color="primary" icon="mdi-account-multiple"></v-icon>
          </template>
          <template v-slot:append>
            <v-icon :color="iconclass" :icon="iconok"></v-icon>
          </template>
          <v-card-text>Total: {{ globalGroupNames.length }}</v-card-text>
          <v-card-actions>
            <v-btn color="teal-accent-4" variant="text" @click="gotoGroups">
              Learn More
            </v-btn>
          </v-card-actions>
        </v-card>
      </v-col>
    </v-row>

  </v-container>
</template>


<script setup lang="ts">
import { ref, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { globalBrokers, globalGroupNames, globalMetadata, globalTopicNames } from "../datas/kafka";
import { kafka } from "../wailsjs/go/models";


const router = useRouter(); 
const { query, params } = useRoute();
// console.log('{ query, params } = useRoute() ', query, params);

// const brokers = query.brokers;
const topics = query.topics;
const groups = query.groups;

let controller = ref('');
let iconclass = ref('');
let iconok = ref('mdi-lan-disconnect');


// 监听类型 ref 的变化
watch(globalMetadata, (newValue: kafka.MetadataResponse, oldValue: kafka.MetadataResponse) => {
  // console.log('globalMetadata watch ', newValue, oldValue)
  if (newValue.ClusterID === null || newValue.ClusterID === undefined || newValue.ClusterID === '') {
    controller.value = 'Not connected';
    iconclass.value = '';
    iconok.value = 'mdi-lan-disconnect';
  } else {
    controller.value = newValue.Controller.Host + ':' + newValue.Controller.Port;
    iconclass.value = 'success';
    iconok.value = 'mdi-check';
  }
}, { deep: true });

const gotoTopics = () => {
  // router.push('Topics');
  router.push({
    name: 'Topics',
    query: { topics: topics }
  });
}

const gotoGroups = () => {
  router.push({
    name: 'Groups',
    query: { groups: groups }
  });
}

const gotoRoute = (routeName: string) => {
  router.push({
    name: routeName,
    query: { }
  });
}
</script>
